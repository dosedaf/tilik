import pandas as pd


class ValidationError(ValueError):
    """Raised when transformed data fails a validation rule."""


def _expect(condition: bool, message: str) -> None:
    if not condition:
        raise ValidationError(message)


def _expect_int64(df: pd.DataFrame, col: str) -> None:
    _expect(
        bool(df[col].dtype == 'int64'),
        f"{col}: expected int64 dtype, got {df[col].dtype}",
    )


def _expect_string(df: pd.DataFrame, col: str) -> None:
    _expect(
        bool(pd.api.types.is_string_dtype(df[col])),
        f"{col}: expected string dtype, got {df[col].dtype}",
    )


def _expect_datetime(df: pd.DataFrame, col: str) -> None:
    _expect(
        bool(pd.api.types.is_datetime64_dtype(df[col])),
        f"{col}: expected datetime dtype, got {df[col].dtype}",
    )


def _expect_non_negative(df: pd.DataFrame, col: str) -> None:
    _expect(bool((df[col] >= 0).all()), f"{col}: expected non-negative values")


def _expect_not_na(df: pd.DataFrame, col: str) -> None:
    _expect(bool(df[col].notna().all()), f"{col}: contains missing values")


def require_columns(df: pd.DataFrame, required: set[str]) -> None:
    missing = required.difference(df.columns)
    if missing:
        raise ValidationError(f'missing columns: {missing}')


def _check_no_literal_nan(df: pd.DataFrame, columns: tuple[str, ...]) -> None:
    for col in columns:
        values = df[col].fillna('').astype(str).str.strip().str.lower()
        if values.eq('nan').any():
            raise ValidationError(f"{col} contains literal 'nan'")


def validate_tender(df: pd.DataFrame) -> None:
    required = {
        'kategori', 'kode_tender', 'nama_tender', 'kode_rup', 'sumber_dana', 'tanggal_pembuatan',
        'k/l/pd/instansi_lainnya', 'status', 'satuan_kerja', 'jenis_pengadaan',
        'metode_pengadaan', 'reverse_auction', 'tahun_anggaran',
        'nilai_pagu_(dalam_rupiah)', 'nilai_hps_(dalam_rupiah)', 'jenis_kontrak',
        'lokasi_pekerjaan', 'jumlah_peserta', 'pemenang', 'pemenang_berkontrak', 'url',
    }
    require_columns(df, required)

    _expect_int64(df, 'kode_tender')
    _expect_string(df, 'nama_tender')
    _expect_int64(df, 'kode_rup')
    _expect_string(df, 'sumber_dana')
    _expect_string(df, 'k/l/pd/instansi_lainnya')
    _expect_string(df, 'status')
    _expect_string(df, 'satuan_kerja')
    _expect_string(df, 'jenis_pengadaan')
    _expect_string(df, 'metode_pengadaan')
    _expect_string(df, 'reverse_auction')
    _expect_datetime(df, 'tanggal_pembuatan')
    _expect_string(df, 'tahun_anggaran')
    _expect_int64(df, 'nilai_pagu_(dalam_rupiah)')
    _expect_int64(df, 'nilai_hps_(dalam_rupiah)')
    _expect_string(df, 'jenis_kontrak')
    _expect_string(df, 'lokasi_pekerjaan')
    _expect_int64(df, 'jumlah_peserta')
    _expect_string(df, 'pemenang')
    _expect_string(df, 'pemenang_berkontrak')
    _check_no_literal_nan(df, ('pemenang', 'pemenang_berkontrak'))
    _expect_string(df, 'url')

    _expect_non_negative(df, 'nilai_pagu_(dalam_rupiah)')
    _expect_non_negative(df, 'nilai_hps_(dalam_rupiah)')
    _expect_non_negative(df, 'jumlah_peserta')
    _expect_not_na(df, 'kode_tender')
    _expect_not_na(df, 'nama_tender')


def validate_nontender(df: pd.DataFrame) -> None:
    required = {
        'kategori', 'kode_paket', 'nama_paket', 'kode_rup', 'sumber_dana', 'tanggal_pembuatan',
        'k/l/pd/instansi_lainnya', 'status', 'satuan_kerja', 'jenis_pengadaan',
        'metode_pengadaan', 'khusus_orang_asli_papua_(oap)', 'tahun_anggaran',
        'nilai_pagu_(dalam_rupiah)', 'nilai_hps_(dalam_rupiah)', 'jenis_kontrak',
        'lokasi_pekerjaan', 'jumlah_peserta',
        'pemenang', 'pemenang_berkontrak', 'url',
    }
    require_columns(df, required)

    _expect_int64(df, 'kode_paket')
    _expect_string(df, 'nama_paket')
    _expect_int64(df, 'kode_rup')
    _expect_string(df, 'sumber_dana')
    _expect_datetime(df, 'tanggal_pembuatan')
    _expect_string(df, 'tahun_anggaran')
    _expect_int64(df, 'nilai_pagu_(dalam_rupiah)')
    _expect_int64(df, 'nilai_hps_(dalam_rupiah)')
    _expect_int64(df, 'jumlah_peserta')
    _expect_string(df, 'pemenang')
    _expect_string(df, 'pemenang_berkontrak')
    _check_no_literal_nan(df, ('pemenang', 'pemenang_berkontrak'))

    _expect_non_negative(df, 'nilai_pagu_(dalam_rupiah)')
    _expect_non_negative(df, 'nilai_hps_(dalam_rupiah)')
    _expect_non_negative(df, 'jumlah_peserta')
    _expect_not_na(df, 'kode_paket')
    _expect_not_na(df, 'nama_paket')


def validate_pencatatan(df: pd.DataFrame) -> None:
    required = {
        'kategori', 'kode_paket', 'nama_paket', 'kode_rup', 'sumber_dana', 'tanggal_pembuatan',
        'k/l/pd/instansi_lainnya', 'status', 'satuan_kerja', 'jenis_pengadaan',
        'metode_pengadaan', 'tahun_anggaran', 'nilai_pagu_paket_(dalam_rupiah)',
        'realisasi', 'url',
    }
    require_columns(df, required)

    _expect_int64(df, 'kode_paket')
    _expect_string(df, 'nama_paket')
    _expect_int64(df, 'kode_rup')
    _expect_string(df, 'sumber_dana')
    _expect_datetime(df, 'tanggal_pembuatan')
    _expect_string(df, 'tahun_anggaran')
    _expect_int64(df, 'nilai_pagu_paket_(dalam_rupiah)')
    _expect_string(df, 'realisasi')

    _expect_non_negative(df, 'nilai_pagu_paket_(dalam_rupiah)')
    _expect_not_na(df, 'kode_paket')
    _expect_not_na(df, 'nama_paket')


def validate_swakelola(df: pd.DataFrame) -> None:
    required = {
        'kategori', 'kode_swakelola', 'nama_swakelola', 'kode_rup', 'sumber_dana', 'tanggal_pembuatan',
        'k/l/pd', 'status', 'satuan_kerja', 'tahun_anggaran',
        'nilai_pagu_paket_(dalam_rupiah)',
        'realisasi', 'url',
    }
    require_columns(df, required)

    _expect_int64(df, 'kode_swakelola')
    _expect_string(df, 'nama_swakelola')
    _expect_int64(df, 'kode_rup')
    _expect_string(df, 'sumber_dana')
    _expect_datetime(df, 'tanggal_pembuatan')
    _expect_string(df, 'tahun_anggaran')
    _expect_int64(df, 'nilai_pagu_paket_(dalam_rupiah)')
    _expect_string(df, 'realisasi')

    _expect_non_negative(df, 'nilai_pagu_paket_(dalam_rupiah)')
    _expect_not_na(df, 'kode_swakelola')
    _expect_not_na(df, 'nama_swakelola')


def validate_paket(df: pd.DataFrame) -> None:
    _expect_not_na(df, 'kode_paket')
    _expect(bool((df['kode_paket'] > 0).all()), 'kode_paket: expected positive values')
    _expect_non_negative(df, 'nilai_pagu')
    _expect_non_negative(df, 'nilai_hps')
    _expect_non_negative(df, 'nilai_kontrak')
    allowed = {'tender', 'nontender', 'pencatatan', 'swakelola'}
    _expect(
        set(df['kategori'].unique()).issubset(allowed),
        f"kategori: unexpected values {set(df['kategori'].unique()) - allowed}",
    )


def validate_child(df: pd.DataFrame) -> None:
    _expect_not_na(df, 'kode_paket')
    _expect_non_negative(df, 'harga_penawaran')
    _expect_non_negative(df, 'harga_terkoreksi')
