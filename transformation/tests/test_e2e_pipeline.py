import contextlib
import json
import sys
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import duckdb
import pandas as pd

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))

import gold
from spse.warehouse import generate_manifest, load_warehouse

FIXTURES = Path(__file__).resolve().parent / "fixtures"
SPSE_FIXTURES = FIXTURES / "spse"
MALFORMED_FIXTURES = FIXTURES / "spse_malformed"


def _assert_no_literal_nan(test: unittest.TestCase, df: pd.DataFrame, label: str) -> None:
    for col in df.columns:
        values = df[col].fillna("").astype(str).str.strip().str.lower()
        test.assertFalse(values.eq("nan").any(), f"{label}.{col} contains literal 'nan'")


class TestE2EPipeline(unittest.TestCase):
    def test_raw_csv_to_duckdb_end_to_end(self):
        with tempfile.TemporaryDirectory() as tmp:
            tmp_path = Path(tmp)
            silver = tmp_path / "silver"
            warehouse = tmp_path / "warehouse"
            warehouse_path = warehouse / "tilik.duckdb"

            with (
                contextlib.chdir(tmp_path),
                patch.object(gold, "BASE_PATH", SPSE_FIXTURES),
                patch.object(gold, "SILVER_PATH", silver),
                patch.object(gold, "WAREHOUSE_DIR", warehouse),
                patch.object(gold, "WAREHOUSE_PATH", warehouse_path),
            ):
                legacy_paths = gold.run_legacy_cleaned()

                expected_legacy = {
                    "tender": SPSE_FIXTURES / "testkab" / "2025" / "ing2" / "tender.csv",
                    "nontender": SPSE_FIXTURES / "testkab" / "2025" / "ing2" / "nontender.csv",
                    "pencatatan": SPSE_FIXTURES / "testkab" / "2025" / "ing2" / "pencatatan.csv",
                    "swakelola": SPSE_FIXTURES / "testkab" / "2025" / "ing2" / "swakelola.csv",
                }
                self.assertEqual(
                    {name: paths for name, paths in legacy_paths.items()},
                    {name: [path] for name, path in expected_legacy.items()},
                )

                cleaned_dir = tmp_path / "data" / "testkab" / "2025" / "ing2"
                for name in expected_legacy:
                    self.assertTrue((cleaned_dir / f"{name}_cleaned.csv").exists())

                tender_clean = pd.read_csv(cleaned_dir / "tender_cleaned.csv")
                self.assertEqual(tender_clean["kode_tender"].tolist(), [1001, 1002])
                self.assertEqual(
                    tender_clean["tahun_anggaran"].tolist(), ["APBD 2025", "APBD 2026"]
                )
                self.assertEqual(
                    tender_clean["pemenang_berkontrak"].fillna("").tolist(), ["", ""]
                )
                self.assertTrue(
                    tender_clean["tanggal_pembuatan"].iloc[0].startswith("2025-07-23")
                )
                _assert_no_literal_nan(self, tender_clean, "tender_cleaned")

                nontender_clean = pd.read_csv(cleaned_dir / "nontender_cleaned.csv")
                self.assertEqual(sorted(nontender_clean["nama_paket"]), [
                    "Pengadaan Contoh N1",
                    "Pengadaan Contoh N2",
                ])
                self.assertEqual(
                    nontender_clean["pemenang_berkontrak"].fillna("").tolist(), ["", ""]
                )
                _assert_no_literal_nan(self, nontender_clean, "nontender_cleaned")

                parquet_paths, lineage = gold.run_detail_tables()
                self.assertEqual(set(parquet_paths), {"paket", "peserta", "evaluasi"})
                for name in parquet_paths:
                    self.assertTrue((silver / f"{name}.parquet").exists())

                paket = pd.read_parquet(parquet_paths["paket"])
                self.assertEqual(sorted(paket["kode_paket"].tolist()), [1001, 1002])
                self.assertEqual(set(paket["pemda"]), {"testkab"})
                self.assertEqual(set(paket["tahun"]), {2025})
                self.assertEqual(set(paket["ingestion_id"]), {"ing2"})
                self.assertEqual(set(paket["tahun_anggaran"]), {"APBD 2025", "APBD 2026"})
                _assert_no_literal_nan(self, paket, "paket")

                peserta = pd.read_parquet(parquet_paths["peserta"])
                self.assertEqual(len(peserta), 2)
                self.assertEqual(set(peserta["kode_paket"].astype(int)), {1001})
                self.assertEqual(set(peserta["pemda"]), {"testkab"})
                self.assertEqual(set(peserta["tahun"]), {2025})
                self.assertEqual(set(peserta["ingestion_id"]), {"ing2"})
                _assert_no_literal_nan(self, peserta, "peserta")

                evaluasi = pd.read_parquet(parquet_paths["evaluasi"])
                self.assertEqual(len(evaluasi), 1)
                self.assertEqual(set(evaluasi["kode_paket"].astype(int)), {1001})
                self.assertEqual(set(evaluasi["pemda"]), {"testkab"})
                self.assertEqual(set(evaluasi["tahun"]), {2025})
                self.assertEqual(set(evaluasi["ingestion_id"]), {"ing2"})
                _assert_no_literal_nan(self, evaluasi, "evaluasi")

                self.assertEqual(len(lineage), 3)
                self.assertEqual(
                    {
                        (
                            entry["table_name"],
                            entry["pemda"],
                            entry["tahun"],
                            entry["ingestion_id"],
                            Path(entry["source_file"]).name,
                        )
                        for entry in lineage
                    },
                    {
                        ("paket", "testkab", 2025, "ing2", "paket_tender.csv"),
                        ("peserta", "testkab", 2025, "ing2", "peserta_tender.csv"),
                        ("evaluasi", "testkab", 2025, "ing2", "evaluasi_tender.csv"),
                    },
                )

                realisasi_path = gold.run_realisasi(legacy_paths)
                self.assertIsNotNone(realisasi_path)
                assert realisasi_path is not None
                self.assertTrue(realisasi_path.exists())

                realisasi = pd.read_parquet(realisasi_path)
                self.assertEqual(len(realisasi), 3)
                _assert_no_literal_nan(self, realisasi, "realisasi")
                rows = realisasi.sort_values(["kode_paket", "urutan"]).reset_index(drop=True)
                self.assertEqual(rows["kode_paket"].tolist(), [3001, 3001, 5001])
                self.assertEqual(rows["urutan"].tolist(), [1, 2, 1])
                self.assertEqual(
                    rows["jenis"].tolist(),
                    ["Arah 12.262.540", "Arah des 2 4.996.253", "Kuitansi A2"],
                )
                self.assertEqual(
                    rows["nilai"].tolist(),
                    ["Rp. 12.262.540,00", "Rp. 4.996.253,00", "Rp. 200.000,00"],
                )
                self.assertEqual(
                    rows["tanggal"].tolist(),
                    [
                        "2024-12-31 00:00:00",
                        "2025-12-24 00:00:00",
                        "2025-05-28 00:00:00",
                    ],
                )
                self.assertEqual(set(rows["pemda"]), {"testkab"})
                self.assertEqual(set(rows["tahun"]), {2025})
                self.assertEqual(set(rows["ingestion_id"]), {"ing2"})

                parquet_paths["realisasi"] = realisasi_path

                warehouse.mkdir(parents=True, exist_ok=True)
                conn = duckdb.connect(str(warehouse_path))
                try:
                    row_counts = load_warehouse(conn, parquet_paths, lineage)
                    manifest_path = generate_manifest(conn, warehouse)

                    self.assertEqual(
                        row_counts,
                        {"paket": 2, "peserta": 2, "evaluasi": 1, "realisasi": 3},
                    )

                    tables = set(
                        conn.execute(
                            "SELECT table_schema, table_name "
                            "FROM information_schema.tables "
                            "WHERE table_schema IN ('spse', 'meta')"
                        ).fetchall()
                    )
                    self.assertEqual(
                        tables,
                        {
                            ("spse", "paket"),
                            ("spse", "peserta"),
                            ("spse", "evaluasi"),
                            ("spse", "realisasi"),
                            ("meta", "runs"),
                            ("meta", "lineage"),
                        },
                    )

                    runs = conn.execute(
                        "SELECT table_name, row_count FROM meta.runs ORDER BY table_name"
                    ).fetchall()
                    self.assertEqual(
                        runs,
                        [
                            ("evaluasi", 1),
                            ("paket", 2),
                            ("peserta", 2),
                            ("realisasi", 3),
                        ],
                    )
                    lineage_count = conn.execute(
                        "SELECT COUNT(*) FROM meta.lineage"
                    ).fetchone()
                    self.assertEqual(lineage_count[0], 3)

                    def columns(schema: str, table: str) -> dict[str, str]:
                        return dict(
                            conn.execute(
                                "SELECT column_name, data_type "
                                "FROM information_schema.columns "
                                "WHERE table_schema = ? AND table_name = ? "
                                "ORDER BY ordinal_position",
                                [schema, table],
                            ).fetchall()
                        )

                    paket_columns = columns("spse", "paket")
                    self.assertEqual(paket_columns["kode_paket"], "BIGINT")
                    self.assertEqual(paket_columns["nilai_pagu"], "BIGINT")
                    self.assertEqual(paket_columns["nilai_hps"], "BIGINT")
                    self.assertEqual(paket_columns["nilai_kontrak"], "BIGINT")

                    for table in ("peserta", "evaluasi"):
                        child_columns = columns("spse", table)
                        self.assertEqual(child_columns["harga_penawaran"], "BIGINT")
                        self.assertEqual(child_columns["harga_terkoreksi"], "BIGINT")

                    self.assertEqual(columns("spse", "realisasi")["kode_paket"], "BIGINT")
                    self.assertEqual(columns("meta", "runs")["row_count"], "BIGINT")
                    self.assertEqual(columns("meta", "lineage")["tahun"], "INTEGER")

                    self.assertTrue(manifest_path.exists())
                    self.assertTrue((warehouse / "schema_manifest.md").exists())
                    manifest = json.loads(manifest_path.read_text(encoding="utf-8"))
                    self.assertEqual(manifest["engine"], "duckdb")
                    self.assertIn("generated_at", manifest)

                    for schema, manifest_tables in manifest["schemas"].items():
                        for table, entry in manifest_tables.items():
                            count = conn.execute(
                                f"SELECT COUNT(*) FROM {schema}.{table}"
                            ).fetchone()
                            self.assertEqual(entry["row_count"], count[0])

                            for col, dtype in entry["columns"].items():
                                if dtype != "VARCHAR":
                                    continue
                                bad = conn.execute(
                                    f'SELECT COUNT(*) FROM {schema}.{table} '
                                    f'WHERE lower(trim("{col}")) = \'nan\''
                                ).fetchone()
                                self.assertEqual(
                                    bad[0],
                                    0,
                                    f"{schema}.{table}.{col} contains literal 'nan'",
                                )
                finally:
                    conn.close()

    def test_malformed_fixture_fails_and_skips_warehouse(self):
        with tempfile.TemporaryDirectory() as tmp:
            tmp_path = Path(tmp)
            warehouse_dir = tmp_path / "warehouse"
            warehouse_path = warehouse_dir / "tilik.duckdb"

            with (
                contextlib.chdir(tmp_path),
                patch.object(gold, "BASE_PATH", MALFORMED_FIXTURES),
                patch.object(gold, "SILVER_PATH", tmp_path / "silver"),
                patch.object(gold, "WAREHOUSE_DIR", warehouse_dir),
                patch.object(gold, "WAREHOUSE_PATH", warehouse_path),
            ):
                with self.assertRaises(gold.EtlError) as ctx:
                    gold.main()

            message = str(ctx.exception)
            self.assertIn("missing columns", message)
            self.assertIn("url", message)
            self.assertIn("spse_malformed", message)
            self.assertFalse(warehouse_path.exists())


if __name__ == "__main__":
    unittest.main()
