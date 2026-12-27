import io
import sys
import unittest
from pathlib import Path

import pandas as pd

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))

from gold import _transform_nontender, _transform_tender
from spse.validate import ValidationError, validate_nontender, validate_tender

TENDER_CSV = """kategori,nama_tender,kode_tender,kode_rup,sumber_dana,tanggal_pembuatan,k/l/pd/instansi_lainnya,status,satuan_kerja,jenis_pengadaan,metode_pengadaan,reverse_auction,tahun_anggaran,nilai_pagu_(dalam_rupiah),nilai_hps_(dalam_rupiah),jenis_kontrak,lokasi_pekerjaan,jumlah_peserta,pemenang,pemenang_berkontrak,url
tender,Tender A,1,2,APBD,01 Januari 2026,K/L/PD,aktif,Satker,Pekerjaan,Tender,Tidak,2026 APBD,100,90,Lumpsum,Jakarta,3,PT A,,https://example.com
"""

NONTENDER_CSV = """kategori,nama_paket,kode_paket,kode_rup,sumber_dana,tanggal_pembuatan,k/l/pd/instansi_lainnya,status,satuan_kerja,jenis_pengadaan,metode_pengadaan,khusus_orang_asli_papua_(oap),tahun_anggaran,nilai_pagu_(dalam_rupiah),nilai_hps_(dalam_rupiah),jenis_kontrak,lokasi_pekerjaan,jumlah_peserta,pemenang,pemenang_berkontrak,url
nontender,Paket A,1,2,APBD,01 Januari 2026,K/L/PD,aktif,Satker,Barang,Pengadaan Langsung,0,2026 APBD,100,90,Lumpsum,Jakarta,3,PT A,,https://example.com
"""


class TestBlankPemenangBerkontrak(unittest.TestCase):
    def test_tender_blank_winner_stays_empty(self):
        df = pd.read_csv(io.StringIO(TENDER_CSV))
        df = _transform_tender(df)

        self.assertEqual(df['pemenang_berkontrak'].tolist(), [''])
        validate_tender(df)

    def test_nontender_blank_winner_stays_empty(self):
        df = pd.read_csv(io.StringIO(NONTENDER_CSV))
        df = _transform_nontender(df)

        self.assertEqual(df['pemenang_berkontrak'].tolist(), [''])
        validate_nontender(df)

    def test_validation_rejects_literal_nan(self):
        df = pd.read_csv(io.StringIO(TENDER_CSV))
        df = _transform_tender(df)
        df['pemenang_berkontrak'] = 'nan'

        with self.assertRaisesRegex(ValidationError, "literal 'nan'"):
            validate_tender(df)


if __name__ == '__main__':
    unittest.main()
