from dataclasses import dataclass


PAKET_COLUMNS = [
    "kategori",
    "kode_paket",
    "nama_paket",
    "kode_rup",
    "nama_rup",
    "sumber_dana_rup",
    "tanggal_pembuatan",
    "tahun_anggaran",
    "instansi",
    "satuan_kerja",
    "status",
    "jenis_pengadaan",
    "metode_pengadaan",
    "reverse_auction",
    "oap",
    "jenis_kontrak",
    "lokasi_pekerjaan",
    "kualifikasi_usaha",
    "jumlah_peserta",
    "nilai_pagu",
    "nilai_hps",
    "pemenang",
    "pemenang_berkontrak",
    "nilai_kontrak",
    "nilai_pdn",
    "nilai_umk",
    "npwp_pemenang",
    "alamat_pemenang",
    "uraian_pdf_url",
    "url",
    "pemda",
    "tahun",
    "ingestion_id",
]

PESERTA_COLUMNS = [
    "kategori",
    "kode_paket",
    "urutan",
    "nama",
    "npwp",
    "harga_penawaran",
    "harga_terkoreksi",
    "pemda",
    "tahun",
    "ingestion_id",
]

EVALUASI_COLUMNS = [
    "kategori",
    "kode_paket",
    "urutan",
    "nama",
    "npwp",
    "harga_penawaran",
    "harga_terkoreksi",
    "alasan",
    "raw_cells",
    "pemda",
    "tahun",
    "ingestion_id",
]

REALISASI_COLUMNS = [
    "kategori",
    "kode_paket",
    "urutan",
    "jenis",
    "nilai",
    "tanggal",
    "pemda",
    "tahun",
    "ingestion_id",
]

PAKET_STRING_COLUMNS = [
    "kategori",
    "nama_paket",
    "nama_rup",
    "sumber_dana_rup",
    "instansi",
    "satuan_kerja",
    "status",
    "jenis_pengadaan",
    "metode_pengadaan",
    "reverse_auction",
    "oap",
    "jenis_kontrak",
    "lokasi_pekerjaan",
    "kualifikasi_usaha",
    "pemenang",
    "pemenang_berkontrak",
    "npwp_pemenang",
    "alamat_pemenang",
    "uraian_pdf_url",
    "url",
    "pemda",
    "ingestion_id",
]

PAKET_INT64_COLUMNS = [
    "kode_paket",
    "kode_rup",
    "jumlah_peserta",
    "nilai_pagu",
    "nilai_hps",
    "nilai_kontrak",
    "nilai_pdn",
    "nilai_umk",
    "tahun",
]

CHILD_STRING_COLUMNS = [
    "kategori",
    "kode_paket",
    "nama",
    "npwp",
    "pemda",
    "ingestion_id",
]

CHILD_INT64_COLUMNS = [
    "harga_penawaran",
    "harga_terkoreksi",
]

SEMANTICS: dict[str, dict[str, str]] = {
    "spse.paket": {
        "grain": "one row per procurement package (paket), all categories unified",
        "kategori": "package category: tender, nontender, pencatatan (non-SPK commitment), swakelola (self managed)",
        "kode_paket": "SPSE package ID, primary key within spse",
        "kode_rup": "planning-level package ID, joins to sirup.penyedia.id and sirup.swakelola.id",
        "nilai_pagu": "budget ceiling in rupiah",
        "nilai_hps": "official price estimate (HPS) in rupiah, null when category does not publish it",
        "nilai_kontrak": "contract value won by the vendor in rupiah, null when not yet contracted",
        "pemenang": "winning vendor name",
        "npwp_pemenang": "winning vendor tax ID, masked by the source, never a real NPWP",
        "uraian_pdf_url": "source document link for the work description PDF",
        "pemda": "region slug of the SPSE portal the row came from",
        "ingestion_id": "timestamp of the scrape run the row came from",
    },
    "spse.peserta": {
        "grain": "one row per bidder per package, child of spse.paket on kode_paket",
        "harga_penawaran": "bid price in rupiah",
        "npwp": "bidder tax ID, masked by the source",
    },
    "spse.evaluasi": {
        "grain": "one row per bidder evaluation outcome per package, child of spse.paket on kode_paket",
        "alasan": "free text disqualification or evaluation notes, pipe separated when multiple",
        "raw_cells": "verbatim table cells from the source page, pipe separated, kept for auditing",
    },
    "spse.realisasi": {
        "grain": "one row per realization entry per package, child of spse.paket on kode_paket",
        "nilai": "realized amount in rupiah",
    },
}

JOIN_KEYS: dict[str, list[str]] = {
    "spse.paket": ["kode_paket", "kode_rup", "pemda", "tahun"],
    "spse.peserta": ["kode_paket"],
    "spse.evaluasi": ["kode_paket"],
    "spse.realisasi": ["kode_paket"],
}


@dataclass
class TableSpec:
    name: str
    csv_filename: str
    columns: list[str]
    string_columns: list[str]
    int64_columns: list[str]


TABLE_SPECS: list[TableSpec] = [
    TableSpec("paket", "paket_*.csv", PAKET_COLUMNS, PAKET_STRING_COLUMNS, PAKET_INT64_COLUMNS),
    TableSpec("peserta", "peserta_*.csv", PESERTA_COLUMNS, CHILD_STRING_COLUMNS, CHILD_INT64_COLUMNS),
    TableSpec("evaluasi", "evaluasi_*.csv", EVALUASI_COLUMNS, CHILD_STRING_COLUMNS, CHILD_INT64_COLUMNS),
]
