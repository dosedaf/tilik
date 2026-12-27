from pathlib import Path

import pendulum
from airflow.sdk import dag, task

now = pendulum.datetime(2026, 9, 6)

PROJECT_ROOT = Path(__file__).resolve().parent.parent.parent
INGESTION_DIR = PROJECT_ROOT / "ingestion"
TRANSFORMATION_DIR = PROJECT_ROOT / "transformation"
VENV = f"{TRANSFORMATION_DIR}/.venv/bin"

@dag(
    dag_id="tilik_dag_sigma",
    description='tilik orch',
    schedule= None,
    start_date=now
)
def tilik_dag():
    @task.bash
    def ingest() -> str:
        cmd = f'cd {INGESTION_DIR} && go run cmd/ingestion/main.go'
        return cmd

    @task.bash
    def transform() -> str:
        cmd =f'cd {TRANSFORMATION_DIR} && {VENV}/python gold.py'
        return cmd

    ingest() >> transform()

tilik_dag()
