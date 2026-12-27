package spse

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"ingestion/internal/spse/model"
)

func withDataRootOverride(t *testing.T, root string) {
	t.Helper()
	old := dataRootOverride
	dataRootOverride = root
	t.Cleanup(func() { dataRootOverride = old })
}

func exportAndReadCSV(t *testing.T, s *SPSEScraper, ctx ScrapeContext, category string, data []model.Paket) [][]string {
	t.Helper()

	if err := s.ExportToCSV(ctx, data, category); err != nil {
		t.Fatalf("ExportToCSV(%s) error: %v", category, err)
	}

	path := filepath.Join(dataRootOverride, "spse", ctx.Pemda, ctx.Year, ctx.IngestionID, category+".csv")
	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("open exported CSV %s: %v", path, err)
	}
	defer file.Close()

	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatalf("read exported CSV %s: %v", path, err)
	}

	return rows
}

func TestExportToCSVEmptyInputReturnsError(t *testing.T) {
	root := t.TempDir()
	withDataRootOverride(t, root)

	s := &SPSEScraper{}
	ctx := ScrapeContext{Pemda: "testkab", Year: "2025", IngestionID: "ing1"}

	for _, category := range []string{"tender", "nontender", "pencatatan", "swakelola"} {
		err := s.ExportToCSV(ctx, nil, category)
		if err == nil {
			t.Fatalf("ExportToCSV(%s, nil) returned nil error", category)
		}
		if !strings.Contains(err.Error(), "no data to export for category "+category) {
			t.Fatalf("ExportToCSV(%s) error = %q, want no data error", category, err)
		}
	}

	if _, err := os.Stat(filepath.Join(root, "spse")); !os.IsNotExist(err) {
		t.Fatalf("empty export should not create data directory, stat err = %v", err)
	}
}

func TestExportToCSVTenderHeaderAndRow(t *testing.T) {
	root := t.TempDir()
	withDataRootOverride(t, root)

	s := &SPSEScraper{}
	ctx := ScrapeContext{Pemda: "testkab", Year: "2025", IngestionID: "ing1"}
	data := []model.Paket{{
		Kategori:         "tender",
		Kode:             "1001",
		Nama:             "Pengadaan Contoh A",
		RUP:              model.RUP{Kode: "2001", Nama: "RUP Contoh A", SumberDana: "APBD"},
		TanggalPembuatan: "23 Juli 2025",
		Instansi:         "Kab. Contoh",
		Status:           "Tender Sudah Selesai",
		Satker:           "Dinas Contoh",
		Tahun:            "APBD 2025",
		Pagu:             100000000,
		URL:              "https://example.invalid/tender/1001",
		Tender: &model.TenderDetail{
			JenisPengadaan:     "Pekerjaan Konstruksi",
			MetodePengadaan:    "Tender",
			ReverseAuction:     "Tidak",
			JenisKontrak:       "Lumpsum",
			HPS:                95000000,
			Lokasi:             "Kab. Contoh",
			KualifikasiUsaha:   "Kecil",
			Peserta:            "2",
			Pemenang:           "PT Contoh Jaya",
			PemenangBerkontrak: "",
		},
	}}

	rows := exportAndReadCSV(t, s, ctx, "tender", data)
	wantHeader := []string{
		"Kategori", "Kode Tender", "Nama Tender", "Kode RUP", "Sumber Dana",
		"Tanggal Pembuatan", "K/L/PD/Instansi Lainnya", "Status", "Satuan Kerja",
		"Jenis Pengadaan", "Metode Pengadaan", "Reverse Auction", "Tahun Anggaran",
		"Nilai Pagu (dalam Rupiah)", "Nilai HPS (dalam Rupiah)", "Jenis Kontrak",
		"Lokasi Pekerjaan", "Kualifikasi Usaha", "Jumlah Peserta", "Pemenang",
		"Pemenang Berkontrak", "URL",
	}
	wantRow := []string{
		"tender", "1001", "Pengadaan Contoh A", "2001", "APBD",
		"23 Juli 2025", "Kab. Contoh", "Tender Sudah Selesai", "Dinas Contoh",
		"Pekerjaan Konstruksi", "Tender", "Tidak", "APBD 2025",
		"100000000", "95000000", "Lumpsum", "Kab. Contoh", "Kecil", "2",
		"PT Contoh Jaya", "", "https://example.invalid/tender/1001",
	}

	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(rows))
	}
	if !reflect.DeepEqual(rows[0], wantHeader) {
		t.Fatalf("header = %#v, want %#v", rows[0], wantHeader)
	}
	if !reflect.DeepEqual(rows[1], wantRow) {
		t.Fatalf("row = %#v, want %#v", rows[1], wantRow)
	}
}

func TestExportToCSVPencatatanRealisasiFormatting(t *testing.T) {
	root := t.TempDir()
	withDataRootOverride(t, root)

	s := &SPSEScraper{}
	ctx := ScrapeContext{Pemda: "testkab", Year: "2025", IngestionID: "ing1"}
	data := []model.Paket{{
		Kategori:         "pencatatan",
		Kode:             "3001",
		Nama:             "Pengadaan Contoh P",
		RUP:              model.RUP{Kode: "4001", Nama: "RUP Contoh P", SumberDana: "APBD"},
		TanggalPembuatan: "10 September 2025",
		Instansi:         "Kab. Contoh",
		Status:           "Paket Sudah Selesai",
		Satker:           "Dinas Contoh",
		Tahun:            "APBD 2025",
		Pagu:             50000000,
		URL:              "https://example.invalid/pencatatan/3001",
		Pencatatan: &model.PencatatanDetail{
			JenisPengadaan:  "Jasa Lainnya",
			MetodePengadaan: "Pengadaan Langsung",
			Realisasi: []model.Realisasi{
				{
					Jenis:   "Arah 12.262.540",
					Nilai:   "Rp. 12.262.540,00",
					Tanggal: time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
				},
				{
					Jenis:   "Arah des 2",
					Nilai:   "Rp. 4.996.253,00",
					Tanggal: time.Date(2025, 12, 24, 0, 0, 0, 0, time.UTC),
				},
			},
		},
	}}

	rows := exportAndReadCSV(t, s, ctx, "pencatatan", data)
	wantHeader := []string{
		"Kategori", "Kode Paket", "Nama Paket", "Kode RUP", "Sumber Dana",
		"Tanggal Pembuatan", "K/L/PD/Instansi Lainnya", "Status", "Satuan Kerja",
		"Jenis Pengadaan", "Metode Pengadaan", "Tahun Anggaran",
		"Nilai Pagu Paket (dalam Rupiah)", "Realisasi", "URL",
	}
	wantRealisasi := "1. Jenis: Arah 12.262.540\nNilai: Rp. 12.262.540,00\nTanggal: 2024-12-31 00:00:00 +0000 UTC\n" +
		"2. Jenis: Arah des 2\nNilai: Rp. 4.996.253,00\nTanggal: 2025-12-24 00:00:00 +0000 UTC"
	wantRow := []string{
		"pencatatan", "3001", "Pengadaan Contoh P", "4001", "APBD",
		"10 September 2025", "Kab. Contoh", "Paket Sudah Selesai", "Dinas Contoh",
		"Jasa Lainnya", "Pengadaan Langsung", "APBD 2025", "50000000",
		wantRealisasi, "https://example.invalid/pencatatan/3001",
	}

	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(rows))
	}
	if !reflect.DeepEqual(rows[0], wantHeader) {
		t.Fatalf("header = %#v, want %#v", rows[0], wantHeader)
	}
	if !reflect.DeepEqual(rows[1], wantRow) {
		t.Fatalf("row = %#v, want %#v", rows[1], wantRow)
	}
}

func TestExportToCSVSwakelolaHeaderAndRow(t *testing.T) {
	root := t.TempDir()
	withDataRootOverride(t, root)

	s := &SPSEScraper{}
	ctx := ScrapeContext{Pemda: "testkab", Year: "2025", IngestionID: "ing1"}
	data := []model.Paket{{
		Kategori:         "swakelola",
		Kode:             "5001",
		Nama:             "Kegiatan Contoh S",
		RUP:              model.RUP{Kode: "6001", Nama: "RUP Contoh S", SumberDana: "APBD"},
		TanggalPembuatan: "26 Mei 2025",
		Instansi:         "Kab. Contoh",
		Status:           "Paket Sudah Selesai",
		Satker:           "Dinas Contoh",
		Tahun:            "APBD 2025",
		Pagu:             25000000,
		URL:              "https://example.invalid/swakelola/5001",
		Swakelola: &model.SwakelolaDetail{
			Realisasi: []model.Realisasi{{
				Jenis:   "Kuitansi A2",
				Nilai:   "Rp. 200.000,00",
				Tanggal: time.Date(2025, 5, 28, 0, 0, 0, 0, time.UTC),
			}},
		},
	}}

	rows := exportAndReadCSV(t, s, ctx, "swakelola", data)
	wantHeader := []string{
		"Kategori", "Kode Swakelola", "Nama Swakelola", "Kode RUP", "Sumber Dana",
		"Tanggal Pembuatan", "K/L/PD", "Status", "Satuan Kerja", "Tahun Anggaran",
		"Nilai Pagu Paket (dalam Rupiah)", "Realisasi", "URL",
	}
	wantRow := []string{
		"swakelola", "5001", "Kegiatan Contoh S", "6001", "APBD",
		"26 Mei 2025", "Kab. Contoh", "Paket Sudah Selesai", "Dinas Contoh",
		"APBD 2025", "25000000",
		"1. Jenis: Kuitansi A2\nNilai: Rp. 200.000,00\nTanggal: 2025-05-28 00:00:00 +0000 UTC",
		"https://example.invalid/swakelola/5001",
	}

	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(rows))
	}
	if !reflect.DeepEqual(rows[0], wantHeader) {
		t.Fatalf("header = %#v, want %#v", rows[0], wantHeader)
	}
	if !reflect.DeepEqual(rows[1], wantRow) {
		t.Fatalf("row = %#v, want %#v", rows[1], wantRow)
	}
}

func TestExportToCSVNonTenderHeaderAndKnownPemenangBug(t *testing.T) {
	root := t.TempDir()
	withDataRootOverride(t, root)

	s := &SPSEScraper{}
	ctx := ScrapeContext{Pemda: "testkab", Year: "2025", IngestionID: "ing1"}
	data := []model.Paket{{
		Kategori:         "nontender",
		Kode:             "1101",
		Nama:             "Pengadaan Contoh N1",
		RUP:              model.RUP{Kode: "2101", Nama: "RUP Contoh N1", SumberDana: "APBD"},
		TanggalPembuatan: "15 Agustus 2025",
		Instansi:         "Kab. Contoh",
		Status:           "Paket Sudah Selesai",
		Satker:           "Dinas Contoh",
		Tahun:            "APBD 2025",
		Pagu:             10000000,
		URL:              "https://example.invalid/nontender/1101",
		NonTender: &model.NonTenderDetail{
			JenisPengadaan:     "Barang",
			MetodePengadaan:    "Pengadaan Langsung",
			OAP:                "0",
			JenisKontrak:       "Lumpsum",
			HPS:                9000000,
			Lokasi:             "Kab. Contoh",
			Peserta:            "1",
			Pemenang:           "PT Pemenang",
			PemenangBerkontrak: "CV Kontrak",
		},
	}}

	rows := exportAndReadCSV(t, s, ctx, "nontender", data)
	wantHeader := []string{
		"Kategori", "Kode Paket", "Nama Paket", "Kode RUP", "Sumber Dana",
		"Tanggal Pembuatan", "K/L/PD/Instansi Lainnya", "Status", "Satuan Kerja",
		"Jenis Pengadaan", "Metode Pengadaan", "Khusus Orang Asli Papua (OAP)",
		"Tahun Anggaran", "Nilai Pagu (dalam Rupiah)", "Nilai HPS (dalam Rupiah)",
		"Jenis Kontrak", "Lokasi Pekerjaan", "Jumlah Peserta", "Pemenang",
		"Pemenang Berkontrak", "URL",
	}

	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(rows))
	}
	if !reflect.DeepEqual(rows[0], wantHeader) {
		t.Fatalf("header = %#v, want %#v", rows[0], wantHeader)
	}

	// Known bug (bugs.txt item 1): the nontender record writes
	// PemenangBerkontrak into both the Pemenang and Pemenang Berkontrak
	// columns. This test pins the current behavior; do not fix here without
	// owner approval.
	pemenangCol := indexOf(rows[0], "Pemenang")
	berkontrakCol := indexOf(rows[0], "Pemenang Berkontrak")
	if rows[1][pemenangCol] != "CV Kontrak" {
		t.Fatalf("Pemenang column = %q, want %q (current bugs.txt item 1 behavior)", rows[1][pemenangCol], "CV Kontrak")
	}
	if rows[1][berkontrakCol] != "CV Kontrak" {
		t.Fatalf("Pemenang Berkontrak column = %q, want %q", rows[1][berkontrakCol], "CV Kontrak")
	}
}

func indexOf(values []string, target string) int {
	for i, v := range values {
		if v == target {
			return i
		}
	}
	return -1
}
