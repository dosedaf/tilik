import pandas as pd


def require_columns(df: pd.DataFrame, required: set[str]):
    missing = required.difference(df.columns)
    assert not missing, f'missing columns: {missing}'


def _assert_no_literal_nan(df: pd.DataFrame, columns: tuple[str, ...]):
    for col in columns:
        values = df[col].fillna('').astype(str).str.strip().str.lower()
        assert not values.eq('nan').any(), f"{col} contains literal 'nan'"


def validate_tender(df: pd.DataFrame):
    required = {
        'kategori', 'kode_tender', 'nama_tender', 'kode_rup', 'sumber_dana', 'tanggal_pembuatan',
        'k/l/pd/instansi_lainnya', 'status', 'satuan_kerja', 'jenis_pengadaan',
        'metode_pengadaan', 'reverse_auction', 'tahun_anggaran',
        'nilai_pagu_(dalam_rupiah)', 'nilai_hps_(dalam_rupiah)', 'jenis_kontrak',
        'lokasi_pekerjaan', 'jumlah_peserta', 'pemenang', 'pemenang_berkontrak', 'url',
    }
    require_columns(df, required)

    assert df['kode_tender'].dtype == 'int64'
    assert pd.api.types.is_string_dtype(df['nama_tender'])
    assert df['kode_rup'].dtype == 'int64'
    assert pd.api.types.is_string_dtype(df['sumber_dana'])
    assert pd.api.types.is_string_dtype(df['k/l/pd/instansi_lainnya'])
    assert pd.api.types.is_string_dtype(df['status'])
    assert pd.api.types.is_string_dtype(df['satuan_kerja'])
    assert pd.api.types.is_string_dtype(df['jenis_pengadaan'])
    assert pd.api.types.is_string_dtype(df['metode_pengadaan'])
    assert pd.api.types.is_string_dtype(df['reverse_auction'])
    assert pd.api.types.is_datetime64_dtype(df['tanggal_pembuatan'])
    assert pd.api.types.is_string_dtype(df['tahun_anggaran'])
    assert df['nilai_pagu_(dalam_rupiah)'].dtype == 'int64'
    assert df['nilai_hps_(dalam_rupiah)'].dtype == 'int64'
    assert pd.api.types.is_string_dtype(df['jenis_kontrak'])
    assert pd.api.types.is_string_dtype(df['lokasi_pekerjaan'])
    assert df['jumlah_peserta'].dtype == 'int64'
    assert pd.api.types.is_string_dtype(df['pemenang'])
    assert pd.api.types.is_string_dtype(df['pemenang_berkontrak'])
    _assert_no_literal_nan(df, ('pemenang', 'pemenang_berkontrak'))
    assert pd.api.types.is_string_dtype(df['url'])

    assert (df['nilai_pagu_(dalam_rupiah)'] >= 0).all()
    assert (df['nilai_hps_(dalam_rupiah)'] >= 0).all()
    assert (df['jumlah_peserta'] >= 0).all()
    assert df['kode_tender'].notna().all()
    assert df['nama_tender'].notna().all()


def validate_nontender(df: pd.DataFrame):
    required = {
        'kategori', 'kode_paket', 'nama_paket', 'kode_rup', 'sumber_dana', 'tanggal_pembuatan',
        'k/l/pd/instansi_lainnya', 'status', 'satuan_kerja', 'jenis_pengadaan',
        'metode_pengadaan', 'khusus_orang_asli_papua_(oap)', 'tahun_anggaran',
        'nilai_pagu_(dalam_rupiah)', 'nilai_hps_(dalam_rupiah)', 'jenis_kontrak',
        'lokasi_pekerjaan', 'jumlah_peserta',
        'pemenang', 'pemenang_berkontrak', 'url',
    }
    require_columns(df, required)

    assert df['kode_paket'].dtype == 'int64'
    assert pd.api.types.is_string_dtype(df['nama_paket'])
    assert df['kode_rup'].dtype == 'int64'
    assert pd.api.types.is_string_dtype(df['sumber_dana'])
    assert pd.api.types.is_datetime64_dtype(df['tanggal_pembuatan'])
    assert pd.api.types.is_string_dtype(df['tahun_anggaran'])
    assert df['nilai_pagu_(dalam_rupiah)'].dtype == 'int64'
    assert df['nilai_hps_(dalam_rupiah)'].dtype == 'int64'
    assert df['jumlah_peserta'].dtype == 'int64'
    assert pd.api.types.is_string_dtype(df['pemenang'])
    assert pd.api.types.is_string_dtype(df['pemenang_berkontrak'])
    _assert_no_literal_nan(df, ('pemenang', 'pemenang_berkontrak'))

    assert (df['nilai_pagu_(dalam_rupiah)'] >= 0).all()
    assert (df['nilai_hps_(dalam_rupiah)'] >= 0).all()
    assert (df['jumlah_peserta'] >= 0).all()
    assert df['kode_paket'].notna().all()
    assert df['nama_paket'].notna().all()


def validate_pencatatan(df: pd.DataFrame):
    required = {
        'kategori', 'kode_paket', 'nama_paket', 'kode_rup', 'sumber_dana', 'tanggal_pembuatan',
        'k/l/pd/instansi_lainnya', 'status', 'satuan_kerja', 'jenis_pengadaan',
        'metode_pengadaan', 'tahun_anggaran', 'nilai_pagu_paket_(dalam_rupiah)',
        'realisasi', 'url',
    }
    require_columns(df, required)

    assert df['kode_paket'].dtype == 'int64'
    assert pd.api.types.is_string_dtype(df['nama_paket'])
    assert df['kode_rup'].dtype == 'int64'
    assert pd.api.types.is_string_dtype(df['sumber_dana'])
    assert pd.api.types.is_datetime64_dtype(df['tanggal_pembuatan'])
    assert pd.api.types.is_string_dtype(df['tahun_anggaran'])
    assert df['nilai_pagu_paket_(dalam_rupiah)'].dtype == 'int64'
    assert pd.api.types.is_string_dtype(df['realisasi'])

    assert (df['nilai_pagu_paket_(dalam_rupiah)'] >= 0).all()
    assert df['kode_paket'].notna().all()
    assert df['nama_paket'].notna().all()


def validate_swakelola(df: pd.DataFrame):
    required = {
        'kategori', 'kode_swakelola', 'nama_swakelola', 'kode_rup', 'sumber_dana', 'tanggal_pembuatan',
        'k/l/pd', 'status', 'satuan_kerja', 'tahun_anggaran',
        'nilai_pagu_paket_(dalam_rupiah)',
        'realisasi', 'url',
    }
    require_columns(df, required)

    assert df['kode_swakelola'].dtype == 'int64'
    assert pd.api.types.is_string_dtype(df['nama_swakelola'])
    assert df['kode_rup'].dtype == 'int64'
    assert pd.api.types.is_string_dtype(df['sumber_dana'])
    assert pd.api.types.is_datetime64_dtype(df['tanggal_pembuatan'])
    assert pd.api.types.is_string_dtype(df['tahun_anggaran'])
    assert df['nilai_pagu_paket_(dalam_rupiah)'].dtype == 'int64'
    assert pd.api.types.is_string_dtype(df['realisasi'])

    assert (df['nilai_pagu_paket_(dalam_rupiah)'] >= 0).all()
    assert df['kode_swakelola'].notna().all()
    assert df['nama_swakelola'].notna().all()


def validate_paket(df: pd.DataFrame):
    assert df['kode_paket'].notna().all()
    assert (df['kode_paket'] > 0).all()
    assert (df['nilai_pagu'] >= 0).all()
    assert (df['nilai_hps'] >= 0).all()
    assert (df['nilai_kontrak'] >= 0).all()
    assert set(df['kategori'].unique()).issubset({'tender', 'nontender', 'pencatatan', 'swakelola'})


def validate_child(df: pd.DataFrame):
    assert df['kode_paket'].notna().all()
    assert (df['harga_penawaran'] >= 0).all()
    assert (df['harga_terkoreksi'] >= 0).all()
