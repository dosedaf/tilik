import logging
from collections.abc import Callable
from dataclasses import dataclass
from pathlib import Path

import duckdb
import pandas as pd
from spse.schema import TABLE_SPECS
from spse.transform import (
    add_provenance,
    coerce_columns,
    dedupe_words,
    extract_realisasi,
    normalize_columns,
    parse_indo_date,
    split_list_field,
    transform_paket,
)
from spse.validate import (
    validate_child,
    validate_nontender,
    validate_paket,
    validate_pencatatan,
    validate_swakelola,
    validate_tender,
)
from spse.warehouse import generate_manifest, load_warehouse

logging.basicConfig(level=logging.INFO, format='%(asctime)s - %(levelname)s - %(message)s')

logger = logging.getLogger(__name__)


class EtlError(RuntimeError):
    """Raised when one or more ETL input files fail.

    Per-file processing is best effort: successful files are still written,
    but any failed file makes the run raise after all files were attempted.
    """


Failures = list[tuple[Path, Exception]]


def _raise_if_failed(stage: str, failures: Failures) -> None:
    if not failures:
        return

    summary = "; ".join(f"{path}: {exc}" for path, exc in failures)
    logger.error(f"{stage}: {len(failures)} file(s) failed: {summary}")
    raise EtlError(f"{stage}: {len(failures)} file(s) failed: {summary}") from failures[0][1]


ROOT = Path(__file__).resolve().parent.parent
BASE_PATH = ROOT / 'data' / 'spse'
SILVER_PATH = ROOT / 'data' / 'silver' / 'spse'
WAREHOUSE_DIR = ROOT / 'data' / 'warehouse'
WAREHOUSE_PATH = WAREHOUSE_DIR / 'tilik.duckdb'


@dataclass
class Category:
    filename: str
    transform: Callable[[pd.DataFrame], pd.DataFrame]
    validate: Callable[[pd.DataFrame], None]


def coerce_int(series: pd.Series) -> pd.Series:
    return pd.to_numeric(series, errors='coerce').fillna(0).astype('int64')


LEGACY_INT_COLUMNS = [
    'nilai_pagu_(dalam_rupiah)',
    'nilai_hps_(dalam_rupiah)',
    'nilai_pagu_paket_(dalam_rupiah)',
    'jumlah_peserta',
]


def coerce_legacy_ints(df: pd.DataFrame) -> pd.DataFrame:
    for col in LEGACY_INT_COLUMNS:
        if col in df.columns:
            df[col] = coerce_int(df[col])

    return df


def _transform_tender(df: pd.DataFrame) -> pd.DataFrame:
    df = normalize_columns(df)
    df['kode_tender'] = coerce_int(df['kode_tender'])
    df['kode_rup'] = coerce_int(df['kode_rup'])
    df['tanggal_pembuatan'] = parse_indo_date(df['tanggal_pembuatan'])
    df['tahun_anggaran'] = dedupe_words(df['tahun_anggaran'])
    df['pemenang_berkontrak'] = df['pemenang_berkontrak'].fillna('').astype(str)
    return coerce_legacy_ints(df)


def _transform_nontender(df: pd.DataFrame) -> pd.DataFrame:
    df = normalize_columns(df)
    df['kode_paket'] = coerce_int(df['kode_paket'])
    df['kode_rup'] = coerce_int(df['kode_rup'])
    df['tanggal_pembuatan'] = parse_indo_date(df['tanggal_pembuatan'])
    df['tahun_anggaran'] = dedupe_words(df['tahun_anggaran'])
    df['pemenang_berkontrak'] = df['pemenang_berkontrak'].fillna('').astype(str)
    return coerce_legacy_ints(df)


def _transform_pencatatan(df: pd.DataFrame) -> pd.DataFrame:
    df = normalize_columns(df)
    df['kode_paket'] = coerce_int(df['kode_paket'])
    df['kode_rup'] = coerce_int(df['kode_rup'])
    df['tanggal_pembuatan'] = parse_indo_date(df['tanggal_pembuatan'])
    df['tahun_anggaran'] = dedupe_words(df['tahun_anggaran'])
    df['realisasi'] = split_list_field(df['realisasi'])
    return coerce_legacy_ints(df)


def _transform_swakelola(df: pd.DataFrame) -> pd.DataFrame:
    df = normalize_columns(df)
    df['kode_swakelola'] = coerce_int(df['kode_swakelola'])
    df['kode_rup'] = coerce_int(df['kode_rup'])
    df['tanggal_pembuatan'] = parse_indo_date(df['tanggal_pembuatan'])
    df['tahun_anggaran'] = dedupe_words(df['tahun_anggaran'])
    df['realisasi'] = split_list_field(df['realisasi'])
    return coerce_legacy_ints(df)


CATEGORIES: dict[str, Category] = {
    "tender": Category("tender.csv", _transform_tender, validate_tender),
    "nontender": Category("nontender.csv", _transform_nontender, validate_nontender),
    "pencatatan": Category("pencatatan.csv", _transform_pencatatan, validate_pencatatan),
    "swakelola": Category("swakelola.csv", _transform_swakelola, validate_swakelola),
}


def discover_files(base_path: Path, filename: str) -> list[Path]:
    return list(base_path.rglob(filename))


def latest_ingestion_per_period(paths: list[Path], key_filename: bool = False) -> list[Path]:
    best: dict[tuple, tuple[str, Path]] = {}
    skipped = 0

    for p in paths:
        try:
            pemda, year, ingestion_id = p.parts[-4], p.parts[-3], p.parts[-2]
        except IndexError:
            logger.warning(f"unexpected path shape, skipping: {p}")
            skipped += 1
            continue

        key: tuple = (pemda, year, p.name) if key_filename else (pemda, year)

        if key not in best or ingestion_id > best[key][0]:
            if key in best:
                logger.info(
                    f"superseding ingestion '{best[key][0]}' "
                    f"with '{ingestion_id}' for {key}"
                )

            best[key] = (ingestion_id, p)

    if skipped:
        logger.warning(f"skipped {skipped} path(s) with unexpected structure")

    return [p for _, p in best.values()]


def run_legacy_cleaned() -> dict[str, list[Path]]:
    """Transform and validate the latest legacy CSVs.

    Partial success policy: every file is attempted, cleaned CSVs for
    successful files are written, and all failures are collected. After all
    categories are processed, raise EtlError if any file failed so the run
    exits non-zero.
    """
    written: dict[str, list[Path]] = {}
    failures: Failures = []

    for cat_name, cat in CATEGORIES.items():
        raw_paths = discover_files(BASE_PATH, cat.filename)
        deduped_paths = latest_ingestion_per_period(raw_paths)

        logger.info(
            f"{cat_name}: {len(raw_paths)} file(s) found, "
            f"{len(deduped_paths)} kept after dedup"
        )

        written[cat_name] = deduped_paths

        for csv_path in deduped_paths:
            try:
                df = pd.read_csv(csv_path)

                df = cat.transform(df)
                cat.validate(df)

                rel = csv_path.relative_to(BASE_PATH)
                out_path = Path('data') / rel.parent / f'{rel.stem}_cleaned.csv'

                out_path.parent.mkdir(parents=True, exist_ok=True)

                df.to_csv(out_path, index=False)

                logger.info(f"wrote {out_path}")

            except Exception as exc:
                logger.exception(f"etl failed for {csv_path}")
                failures.append((csv_path, exc))

    _raise_if_failed("legacy etl", failures)
    return written


def run_detail_tables() -> tuple[dict[str, Path], list[dict]]:
    """Build detail parquet tables from the latest detail CSVs.

    Partial success policy: every file is attempted, parquet tables for
    successful specs are written, and all failures are collected. After all
    specs are processed, raise EtlError if any file failed so the run exits
    non-zero.
    """
    SILVER_PATH.mkdir(parents=True, exist_ok=True)

    parquet_paths: dict[str, Path] = {}
    lineage: list[dict] = []
    failures: Failures = []

    for spec in TABLE_SPECS:
        raw_paths = discover_files(BASE_PATH, spec.csv_filename)
        deduped_paths = latest_ingestion_per_period(raw_paths, key_filename=True)

        frames: list[pd.DataFrame] = []

        for csv_path in deduped_paths:
            try:
                df = pd.read_csv(csv_path)
                df = add_provenance(df, csv_path)
                df = coerce_columns(df, spec.string_columns, spec.int64_columns)

                if spec.name == "paket":
                    df = transform_paket(df)
                    validate_paket(df)
                else:
                    validate_child(df)

                frames.append(df)

                lineage.append({
                    "table_name": spec.name,
                    "source_file": str(csv_path),
                    "pemda": csv_path.parts[-4],
                    "tahun": int(csv_path.parts[-3]),
                    "ingestion_id": csv_path.parts[-2],
                })

            except Exception as exc:
                logger.exception(f"detail etl failed for {csv_path}")
                failures.append((csv_path, exc))

        if not frames:
            logger.warning(f"{spec.name}: no usable files")
            continue

        combined = pd.concat(frames, ignore_index=True)
        combined = combined.drop_duplicates()

        out_path = SILVER_PATH / f"{spec.name}.parquet"
        combined.to_parquet(out_path, index=False)

        parquet_paths[spec.name] = out_path
        logger.info(f"{spec.name}: {len(combined)} rows -> {out_path}")

    _raise_if_failed("detail etl", failures)
    return parquet_paths, lineage


def run_realisasi(legacy_paths: dict[str, list[Path]]) -> Path | None:
    """Extract realization rows from pencatatan and swakelola legacy CSVs.

    Partial success policy: every file is attempted, rows from successful
    files are written to parquet, and all failures are collected. After all
    files are processed, raise EtlError if any file failed so the run exits
    non-zero.
    """
    frames: list[pd.DataFrame] = []
    failures: Failures = []

    for cat_name in ("pencatatan", "swakelola"):
        for csv_path in legacy_paths.get(cat_name, []):
            try:
                df = pd.read_csv(csv_path)
                df = normalize_columns(df)
                df["kode_paket"] = (
                    df["kode_paket"] if "kode_paket" in df.columns
                    else df["kode_swakelola"]
                )
                df = add_provenance(df, csv_path)
                frames.append(extract_realisasi(df))

            except Exception as exc:
                logger.exception(f"realisasi extraction failed for {csv_path}")
                failures.append((csv_path, exc))

    out_path: Path | None = None

    if frames:
        combined = pd.concat(frames, ignore_index=True)

        if not combined.empty:
            out_path = SILVER_PATH / "realisasi.parquet"
            combined.to_parquet(out_path, index=False)
            logger.info(f"realisasi: {len(combined)} rows -> {out_path}")

    _raise_if_failed("realisasi etl", failures)
    return out_path


def main() -> None:
    """Run the full transformation pipeline.

    Best-effort outputs from successful files are written, but any failed file
    raises EtlError from its stage; the warehouse is only loaded when all
    stages succeed, otherwise the process exits non-zero without loading.
    """
    legacy_paths = run_legacy_cleaned()

    parquet_paths, lineage = run_detail_tables()

    realisasi_path = run_realisasi(legacy_paths)
    if realisasi_path is not None:
        parquet_paths["realisasi"] = realisasi_path

    WAREHOUSE_DIR.mkdir(parents=True, exist_ok=True)

    conn = duckdb.connect(str(WAREHOUSE_PATH))
    row_counts = load_warehouse(conn, parquet_paths, lineage)

    manifest_path = generate_manifest(conn, WAREHOUSE_DIR)

    conn.close()

    logger.info(f"warehouse: {row_counts}")
    logger.info(f"manifest: {manifest_path}")


if __name__ == "__main__":
    main()
