import re
from pathlib import Path

import pandas as pd

month_map = {
    "Januari": "Jan", "Februari": "Feb", "Maret": "Mar", "April": "Apr",
    "Mei": "May", "Juni": "Jun", "Juli": "Jul", "Agustus": "Aug",
    "September": "Sep", "Oktober": "Oct", "November": "Nov", "Desember": "Dec",
}

realisasi_pattern = re.compile(
    r"(\d+)\.\s*Jenis:\s*(.*?)\s*Nilai:\s*(.*?)\s*Tanggal:\s*(.*?)(?=\s*\d+\.\s*Jenis:|\Z)",
    re.DOTALL,
)


def normalize_columns(df: pd.DataFrame) -> pd.DataFrame:
    df.columns = df.columns.str.strip().str.lower().str.replace(" ", "_")
    return df


def parse_indo_date(series: pd.Series) -> pd.Series:
    series = series.replace(month_map, regex=True)
    return pd.to_datetime(series, format='%d %b %Y', errors='coerce')


def dedupe_words(series: pd.Series) -> pd.Series:
    return series.astype(str).apply(lambda x: " ".join(dict.fromkeys(x.split())))


def split_list_field(series: pd.Series, sep: str = ";") -> pd.Series:
    return series.fillna("").astype(str).apply(
        lambda x: sep.join(part.strip() for part in x.split(sep) if part.strip())
    )


def add_provenance(df: pd.DataFrame, path: Path) -> pd.DataFrame:
    parts = path.parts
    df["pemda"] = parts[-4]
    df["tahun"] = int(parts[-3])
    df["ingestion_id"] = parts[-2]
    return df


def coerce_columns(df: pd.DataFrame, string_columns: list[str], int64_columns: list[str]) -> pd.DataFrame:
    for col in string_columns:
        if col in df.columns:
            df[col] = df[col].fillna("").astype(str)

    for col in int64_columns:
        if col in df.columns:
            df[col] = pd.to_numeric(df[col], errors="coerce").fillna(0).astype("int64")

    return df


def transform_paket(df: pd.DataFrame) -> pd.DataFrame:
    df["tanggal_pembuatan"] = parse_indo_date(df["tanggal_pembuatan"])
    df["tahun_anggaran"] = dedupe_words(df["tahun_anggaran"])

    tahun = df["tahun_anggaran"].str.extract(r"(\d{4})")[0]
    sumber = df["tahun_anggaran"].str.replace(r"\s*\d{4}\s*$", "", regex=True).str.strip()
    df["tahun_anggaran_tahun"] = pd.to_numeric(tahun, errors="coerce")
    df["tahun_anggaran_sumber"] = sumber

    return df


def extract_realisasi(df: pd.DataFrame) -> pd.DataFrame:
    rows: list[dict] = []

    for _, paket in df.iterrows():
        cell = str(paket.get("realisasi", "") or "")
        if not cell.strip():
            continue

        for match in realisasi_pattern.finditer(cell):
            urutan, jenis, nilai, tanggal = match.groups()
            tanggal_clean = re.sub(r"\s*\+0000 UTC\s*$", "", tanggal.strip())

            rows.append({
                "kategori": paket["kategori"],
                "kode_paket": paket["kode_paket"],
                "urutan": int(urutan),
                "jenis": jenis.strip(),
                "nilai": nilai.strip(),
                "tanggal": tanggal_clean,
                "pemda": paket["pemda"],
                "tahun": paket["tahun"],
                "ingestion_id": paket["ingestion_id"],
            })

    return pd.DataFrame(rows, columns=[
        "kategori", "kode_paket", "urutan", "jenis", "nilai", "tanggal",
        "pemda", "tahun", "ingestion_id",
    ])
