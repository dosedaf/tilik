<table>
  <tr>
    <td style="border: none; vertical-align: middle;">
      <img src="logo.png" width="180">
    </td>
    <td style="border: none; vertical-align: middle;">
      <b>Tilik</b> is a data platform for Indonesian public-sector data (APBD, SIRUP, SPSE).
      It scrapes procurement portals per region, cleans and loads the data into a DuckDB warehouse, and runs the whole pipeline on Airflow.
    </td>
  </tr>
</table>

## Why it's goated

Messy regional data with inconsistent formats from different sources  -> Queryable data

Questions that would take hours of portal clicking become a single query. Keren kan?

## Setup


```sh
git clone https://github.com/dosedaf/tilik && cd tilik

uv venv
uv pip install -p .venv duckdb requests
cd transformation && uv sync && cd ..

cd ingestion && go run cmd/ingestion/main.go && cd ..

cd transformation && uv run python gold.py && cd ..

export OPENROUTER_API_KEY=paste-your-key-here
.venv/bin/python chatbot/chat.py
```


## Chat it

Ask in plain language (English or Indonesian), get real numbers back:

```
you> berapa total harga terkoreksi per tahun?

  tahun | total_harga_terkoreksi
  ------------------------------
  2025  | 580987269667

  → Total harga terkoreksi hanya ada untuk tahun 2025, yaitu sekitar Rp580,99 miliar.
```


## Layout

- `ingestion/` Go scrapers for SPSE, SIRUP, and APBD portals
- `transformation/` Python (pandas + DuckDB) silver cleaning and gold warehouse
- `orchestration/` Airflow 3 DAG chaining ingest → transform
- `chatbot/` text-to-SQL terminal REPL over the warehouse
