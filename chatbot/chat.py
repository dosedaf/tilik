import argparse
import itertools
import json
import os
import re
import sys
import threading
import time
from pathlib import Path
from typing import Self

import duckdb
import requests

PROJECT_ROOT = Path(__file__).resolve().parent.parent
DEFAULT_WAREHOUSE = PROJECT_ROOT / "data" / "warehouse" / "tilik.duckdb"
DEFAULT_MODEL = "z-ai/glm-5.3-flash"
API_URL = "https://openrouter.ai/api/v1/chat/completions"
MAX_QUERY_ROWS = 100
MAX_RETRIES = 2

SYSTEM_PROMPT = """You are a text-to-SQL assistant answering questions about the \
'tilik' data warehouse, an Indonesian government procurement (SPSE) dataset in DuckDB.

Rules:
1. Reply with exactly ONE SQL query in a ```sql fenced block. No other text.
2. Use read-only SELECT queries only. Never modify data.
3. Always include a LIMIT (max {max_rows}) unless aggregating to few rows.
4. Use the provided schema. Qualify tables with their schema (e.g. spse.paket).
5. Money columns are in IDR (BIGINT). 'tahun' means year.
6. Always alias computed or aggregated columns with AS (e.g. COUNT(*) AS jumlah_paket).
7. If the question cannot be answered from the schema, reply with a \
```sql block containing a comment explaining why.
"""


class Spinner:
    FRAMES = "⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏"

    def __init__(self, text: str) -> None:
        self.text = text
        self._stop = threading.Event()
        self._thread: threading.Thread | None = None

    def _spin(self) -> None:
        for frame in itertools.cycle(self.FRAMES):
            if self._stop.is_set():
                break
            print(f"\r  {frame} {self.text}", end="", flush=True)
            time.sleep(0.08)

    def __enter__(self) -> Self:
        self._thread = threading.Thread(target=self._spin, daemon=True)
        self._thread.start()
        return self

    def __exit__(self, *args: object) -> None:
        self._stop.set()
        if self._thread:
            self._thread.join()
        print("\r" + " " * 60 + "\r", end="", flush=True)


def extract_schema(conn: duckdb.DuckDBPyConnection) -> str:
    tables = conn.execute(
        """
        select table_schema, table_name from information_schema.tables
        where table_schema not in ('information_schema', 'pg_catalog')
        order by table_schema, table_name
        """
    ).fetchall()
    parts = []
    for schema, table in tables:
        cols = conn.execute(
            """
            select column_name, data_type from information_schema.columns
            where table_schema = ? and table_name = ?
            order by ordinal_position
            """,
            [schema, table],
        ).fetchall()
        cols_str = ", ".join(f"{name} ({dtype})" for name, dtype in cols)
        parts.append(f"{schema}.{table}: {cols_str}")
    return "\n".join(parts)


def extract_sql(text: str) -> str | None:
    match = re.search(r"```sql\s*(.*?)```", text, re.DOTALL)
    if match:
        return match.group(1).strip()
    match = re.search(r"```(.*?)```", text, re.DOTALL)
    if match:
        return match.group(1).strip()
    return None


def call_llm(messages: list[dict], model: str, api_key: str) -> str:
    for attempt in range(3):
        resp = requests.post(
            API_URL,
            headers={
                "Authorization": f"Bearer {api_key}",
                "Content-Type": "application/json",
            },
            json={"model": model, "messages": messages},
            timeout=60,
        )
        if resp.status_code == 429 and attempt < 2:
            time.sleep(5 * (attempt + 1))
            continue
        if resp.status_code >= 400:
            detail = resp.text[:300]
            raise requests.RequestException(f"HTTP {resp.status_code}: {detail}")
        return resp.json()["choices"][0]["message"]["content"]
    raise requests.RequestException("rate limited after retries (HTTP 429)")


def run_query(
    conn: duckdb.DuckDBPyConnection, sql: str
) -> tuple[list[str], list[tuple], bool]:
    sql = sql.rstrip().rstrip(";")
    cursor = conn.cursor()
    cursor.execute(f"select * from ({sql}) __chat_sub limit {MAX_QUERY_ROWS + 1}")
    rows = cursor.fetchall()
    columns = [desc[0] for desc in cursor.description]
    truncated = len(rows) > MAX_QUERY_ROWS
    return columns, rows[:MAX_QUERY_ROWS], truncated


def print_result(
    sql: str, columns: list[str], rows: list[tuple], show_sql: bool
) -> None:
    if show_sql:
        print(f"\n  SQL> {sql}\n")
    if not rows:
        print("  (no rows returned)")
        return
    widths = [
        max(len(columns[i]), *(len(str(r[i])) for r in rows))
        for i in range(len(rows[0]))
    ]
    header = " | ".join(columns[i].ljust(widths[i]) for i in range(len(rows[0])))
    print(f"  {header}")
    print(f"  {'-' * len(header)}")
    for row in rows:
        print("  " + " | ".join(str(v).ljust(widths[i]) for i, v in enumerate(row)))
    print(f"\n  ({len(rows)} rows)")


def main() -> None:
    parser = argparse.ArgumentParser(description="Chat with the tilik warehouse")
    parser.add_argument("--model", default=DEFAULT_MODEL)
    parser.add_argument("--warehouse", type=Path, default=DEFAULT_WAREHOUSE)
    parser.add_argument(
        "--no-sql", action="store_true", help="do not print the SQL query"
    )
    args = parser.parse_args()

    api_key = os.environ.get("OPENROUTER_API_KEY")
    if not api_key:
        sys.exit("Error: set OPENROUTER_API_KEY (export OPENROUTER_API_KEY=sk-or-...)")

    if not args.warehouse.exists():
        sys.exit(f"Error: warehouse not found at {args.warehouse}")

    conn = duckdb.connect(str(args.warehouse), read_only=True)
    schema = extract_schema(conn)
    system_prompt = SYSTEM_PROMPT.format(max_rows=MAX_QUERY_ROWS) + "\n\nSchema:\n" + schema

    print(f"tilik chatbot | model: {args.model}")
    print(f"warehouse:    {args.warehouse} (read-only)")
    print("type your question, 'exit' to quit\n")

    messages: list[dict] = [{"role": "system", "content": system_prompt}]
    while True:
        try:
            question = input("you> ").strip()
        except (EOFError, KeyboardInterrupt):
            break
        if not question:
            continue
        if question.lower() in ("exit", "quit"):
            break

        messages.append({"role": "user", "content": question})

        for attempt in range(MAX_RETRIES + 1):
            try:
                with Spinner("thinking"):
                    reply = call_llm(messages, args.model, api_key)
            except requests.RequestException as exc:
                print(f"API error: {exc}")
                break

            sql = extract_sql(reply)
            if sql is None:
                print(f"\nassistant> {reply}\n")
                break

            try:
                columns, rows, truncated = run_query(conn, sql)
            except duckdb.Error as exc:
                if attempt < MAX_RETRIES:
                    messages.append(
                        {
                            "role": "assistant",
                            "content": f"```sql\n{sql}\n```",
                        }
                    )
                    messages.append(
                        {
                            "role": "user",
                            "content": (
                                f"That SQL failed with error:\n{exc}\n"
                                "Reply with one corrected query in a ```sql block."
                            ),
                        }
                    )
                    continue
                print(f"\nSQL failed after {MAX_RETRIES + 1} attempts:\n{exc}\n")
                break

            messages.append({"role": "assistant", "content": f"```sql\n{sql}\n```"})
            messages.append(
                {
                    "role": "user",
                    "content": f"Query returned these rows: {json.dumps(rows, default=str)}",
                }
            )
            print_result(sql, columns, rows, show_sql=not args.no_sql)
            if truncated:
                print(f"  (truncated at {MAX_QUERY_ROWS} rows)")

            messages.append(
                {
                    "role": "user",
                    "content": (
                        "Now answer the original question compactly (1-2 sentences, "
                        "same language as the question). Plain text only: no SQL, "
                        "no markdown."
                    ),
                }
            )
            try:
                with Spinner("interpreting"):
                    interpretation = call_llm(messages, args.model, api_key)
                interpretation = re.sub(
                    r"```.*?```", "", interpretation, flags=re.DOTALL
                ).strip()
                messages.append({"role": "assistant", "content": interpretation})
                print(f"\n  → {interpretation}")
            except requests.RequestException as exc:
                print(f"API error (interpretation skipped): {exc}")
            print()
            break


if __name__ == "__main__":
    main()
