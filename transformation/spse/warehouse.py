import json
from datetime import datetime, timezone
from pathlib import Path

import duckdb

from spse.schema import JOIN_KEYS, SEMANTICS


def load_warehouse(
    conn: duckdb.DuckDBPyConnection,
    parquet_paths: dict[str, Path],
    lineage: list[dict],
) -> dict[str, int]:
    conn.execute("CREATE SCHEMA IF NOT EXISTS spse")
    conn.execute("CREATE SCHEMA IF NOT EXISTS meta")

    row_counts: dict[str, int] = {}

    for table, path in parquet_paths.items():
        conn.execute(
            f"CREATE OR REPLACE TABLE spse.{table} AS "
            f"SELECT * FROM read_parquet('{path.as_posix()}')"
        )
        row = conn.execute(f"SELECT COUNT(*) FROM spse.{table}").fetchone()
        count = int(row[0]) if row else 0
        row_counts[table] = count

    conn.execute(
        """
        CREATE OR REPLACE TABLE meta.runs (
            run_at TIMESTAMP,
            table_name VARCHAR,
            row_count BIGINT
        )
        """
    )

    for table, count in row_counts.items():
        conn.execute(
            "INSERT INTO meta.runs VALUES (now(), ?, ?)",
            [table, count],
        )

    conn.execute(
        """
        CREATE OR REPLACE TABLE meta.lineage (
            table_name VARCHAR,
            source_file VARCHAR,
            pemda VARCHAR,
            tahun INTEGER,
            ingestion_id VARCHAR
        )
        """
    )

    for entry in lineage:
        conn.execute(
            "INSERT INTO meta.lineage VALUES (?, ?, ?, ?, ?)",
            [
                entry["table_name"],
                entry["source_file"],
                entry["pemda"],
                entry["tahun"],
                entry["ingestion_id"],
            ],
        )

    return row_counts


def generate_manifest(conn: duckdb.DuckDBPyConnection, out_dir: Path) -> Path:
    tables = conn.execute(
        "SELECT table_schema, table_name FROM information_schema.tables "
        "WHERE table_schema IN ('spse', 'meta') ORDER BY 1, 2"
    ).fetchall()

    now_val = datetime.now(timezone.utc).isoformat()
    manifest: dict = {
        "generated_at": str(now_val),
        "engine": "duckdb",
        "schemas": {},
    }

    for schema, table in tables:
        full_name = f"{schema}.{table}"
        columns = conn.execute(
            """
            SELECT column_name, data_type
            FROM information_schema.columns
            WHERE table_schema = ? AND table_name = ?
            ORDER BY ordinal_position
            """,
            [schema, table],
        ).fetchall()

        entry: dict = {
            "columns": {name: dtype for name, dtype in columns},
        }

        if full_name in SEMANTICS:
            entry["semantics"] = SEMANTICS[full_name]

        if full_name in JOIN_KEYS:
            entry["join_keys"] = JOIN_KEYS[full_name]

        row = conn.execute(f"SELECT COUNT(*) FROM {full_name}").fetchone()
        count = int(row[0]) if row else 0
        entry["row_count"] = count

        manifest["schemas"].setdefault(schema, {})[table] = entry

    out_dir.mkdir(parents=True, exist_ok=True)

    json_path = out_dir / "schema_manifest.json"
    json_path.write_text(json.dumps(manifest, indent=2, ensure_ascii=False))

    md_path = out_dir / "schema_manifest.md"
    md_path.write_text(render_manifest_md(manifest))

    return json_path


def render_manifest_md(manifest: dict) -> str:
    lines = ["# Tilik warehouse schema manifest", ""]

    for schema, tables in manifest["schemas"].items():
        lines.append(f"## schema {schema}")
        lines.append("")

        for table, entry in tables.items():
            lines.append(f"### {schema}.{table} ({entry['row_count']} rows)")
            lines.append("")

            if "semantics" in entry:
                lines.append(f"grain: {entry['semantics'].get('grain', '')}")
                lines.append("")

            lines.append("| column | type | description |")
            lines.append("|---|---|---|")

            semantics = entry.get("semantics", {})

            for col, dtype in entry["columns"].items():
                desc = semantics.get(col, "")
                lines.append(f"| {col} | {dtype} | {desc} |")

            if "join_keys" in entry:
                lines.append("")
                lines.append(f"join keys: {', '.join(entry['join_keys'])}")

            lines.append("")

    return "\n".join(lines)
