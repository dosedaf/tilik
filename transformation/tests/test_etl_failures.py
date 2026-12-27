import contextlib
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import pandas as pd

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))

import gold
from spse.validate import ValidationError, validate_tender

TENDER_HEADER = (
    "kategori,nama_tender,kode_tender,kode_rup,sumber_dana,tanggal_pembuatan,"
    "k/l/pd/instansi_lainnya,status,satuan_kerja,jenis_pengadaan,"
    "metode_pengadaan,reverse_auction,tahun_anggaran,nilai_pagu_(dalam_rupiah),"
    "nilai_hps_(dalam_rupiah),jenis_kontrak,lokasi_pekerjaan,jumlah_peserta,"
    "pemenang,pemenang_berkontrak,url"
)
TENDER_ROW = (
    "tender,Tender A,1,2,APBD,01 Januari 2026,K/L/PD,aktif,Satker,Pekerjaan,"
    "Tender,Tidak,2026 APBD,100,90,Lumpsum,Jakarta,3,PT A,,https://example.com"
)
TENDER_CSV_OK = f"{TENDER_HEADER}\n{TENDER_ROW}\n"
TENDER_CSV_MISSING_URL = (
    f"{TENDER_HEADER.removesuffix(',url')}\n"
    f"{TENDER_ROW.removesuffix(',https://example.com')}\n"
)

PAKET_CSV = (
    "kategori,kode_paket,nama_paket,kode_rup,nama_rup,sumber_dana_rup,"
    "tanggal_pembuatan,tahun_anggaran,instansi,satuan_kerja,status,"
    "jenis_pengadaan,metode_pengadaan,reverse_auction,oap,jenis_kontrak,"
    "lokasi_pekerjaan,kualifikasi_usaha,jumlah_peserta,nilai_pagu,nilai_hps,"
    "pemenang,pemenang_berkontrak,nilai_kontrak,nilai_pdn,nilai_umk,"
    "npwp_pemenang,alamat_pemenang,uraian_pdf_url,url\n"
    "tender,1,Paket A,2,RUP A,APBD,01 Januari 2026,2026 APBD,Instansi,Satker,"
    "aktif,Pekerjaan,Tender,Tidak,0,Lumpsum,Jakarta,Kecil,3,100,90,PT A,,80,"
    "0,0,00.00,X,,https://example.com\n"
)


def _write_csv(base: Path, pemda: str, filename: str, content: str) -> Path:
    path = base / pemda / "2025" / "ing1" / filename
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(content, encoding="utf-8")
    return path


class TestValidationRaises(unittest.TestCase):
    def test_missing_columns_raises_validation_error(self):
        with self.assertRaisesRegex(ValidationError, "missing columns"):
            validate_tender(pd.DataFrame({"kategori": []}))

    def test_validation_still_raises_under_python_O(self):
        code = (
            "import pandas as pd\n"
            "from spse.validate import ValidationError, validate_tender\n"
            "if __debug__:\n"
            "    raise SystemExit(2)\n"
            "try:\n"
            "    validate_tender(pd.DataFrame())\n"
            "except ValidationError:\n"
            "    raise SystemExit(0)\n"
            "raise SystemExit(1)\n"
        )
        result = subprocess.run(
            [sys.executable, "-O", "-c", code],
            cwd=Path(__file__).resolve().parent.parent,
            capture_output=True,
            text=True,
        )
        self.assertEqual(result.returncode, 0, result.stderr)


class TestEtlFailurePolicy(unittest.TestCase):
    def test_clean_legacy_run_still_writes_cleaned_csv(self):
        with tempfile.TemporaryDirectory() as tmp:
            tmp_path = Path(tmp)
            base = tmp_path / "raw"
            csv_path = _write_csv(base, "goodkab", "tender.csv", TENDER_CSV_OK)

            with (
                contextlib.chdir(tmp_path),
                patch.object(gold, "BASE_PATH", base),
                patch.object(gold, "SILVER_PATH", tmp_path / "silver"),
            ):
                written = gold.run_legacy_cleaned()

            self.assertEqual(written["tender"], [csv_path])
            out = tmp_path / "data" / "goodkab" / "2025" / "ing1" / "tender_cleaned.csv"
            self.assertTrue(out.exists())
            df = pd.read_csv(out)
            self.assertEqual(df["pemenang_berkontrak"].fillna("").tolist(), [""])

    def test_clean_detail_run_still_writes_parquet(self):
        with tempfile.TemporaryDirectory() as tmp:
            tmp_path = Path(tmp)
            base = tmp_path / "raw"
            _write_csv(base, "goodkab", "paket_tender.csv", PAKET_CSV)

            with (
                patch.object(gold, "BASE_PATH", base),
                patch.object(gold, "SILVER_PATH", tmp_path / "silver"),
            ):
                paths, lineage = gold.run_detail_tables()

            self.assertEqual(set(paths), {"paket"})
            self.assertTrue(paths["paket"].exists())
            self.assertEqual(len(lineage), 1)

    def test_failed_file_raises_but_good_file_is_still_written(self):
        with tempfile.TemporaryDirectory() as tmp:
            tmp_path = Path(tmp)
            base = tmp_path / "raw"
            _write_csv(base, "goodkab", "tender.csv", TENDER_CSV_OK)
            bad_path = _write_csv(
                base, "badkab", "tender.csv", TENDER_CSV_MISSING_URL
            )

            with (
                contextlib.chdir(tmp_path),
                patch.object(gold, "BASE_PATH", base),
                patch.object(gold, "SILVER_PATH", tmp_path / "silver"),
            ):
                with self.assertRaises(gold.EtlError) as ctx:
                    gold.run_legacy_cleaned()

            message = str(ctx.exception)
            self.assertIn("legacy etl: 1 file(s) failed", message)
            self.assertIn(str(bad_path), message)
            self.assertIn("missing columns", message)

            good_out = tmp_path / "data" / "goodkab" / "2025" / "ing1" / "tender_cleaned.csv"
            bad_out = tmp_path / "data" / "badkab" / "2025" / "ing1" / "tender_cleaned.csv"
            self.assertTrue(good_out.exists())
            self.assertFalse(bad_out.exists())

    def test_main_skips_warehouse_load_when_etl_fails(self):
        with tempfile.TemporaryDirectory() as tmp:
            tmp_path = Path(tmp)
            base = tmp_path / "raw"
            _write_csv(base, "badkab", "tender.csv", TENDER_CSV_MISSING_URL)
            warehouse_dir = tmp_path / "warehouse"
            warehouse_path = warehouse_dir / "tilik.duckdb"

            with (
                contextlib.chdir(tmp_path),
                patch.object(gold, "BASE_PATH", base),
                patch.object(gold, "SILVER_PATH", tmp_path / "silver"),
                patch.object(gold, "WAREHOUSE_DIR", warehouse_dir),
                patch.object(gold, "WAREHOUSE_PATH", warehouse_path),
            ):
                with self.assertRaises(gold.EtlError):
                    gold.main()

            self.assertFalse(warehouse_path.exists())


if __name__ == "__main__":
    unittest.main()
