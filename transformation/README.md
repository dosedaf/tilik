# Transformation

Python ETL from SPSE raw CSVs to cleaned CSVs, parquet tables, and the DuckDB
warehouse.

## Tests

Run the transformation test suite (unit tests plus the raw-CSV to DuckDB
end-to-end test over anonymized fixtures):

```sh
cd transformation && .venv/bin/python -m unittest discover -s tests -v
```

The end-to-end test is `tests/test_e2e_pipeline.py`; its anonymized fixtures
live in `tests/fixtures/`. It runs fully offline in a temporary directory and
is part of the `make check` / CI suite.
