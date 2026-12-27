package spse

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gocolly/colly/v2"

	"ingestion/internal/spse/category"
	"ingestion/internal/spse/model"
)

func loadGoldenFixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return string(data)
}

func withGoldenBaseURL(t *testing.T, server *httptest.Server) {
	t.Helper()
	old := model.BaseURL
	model.BaseURL = server.URL
	t.Cleanup(func() { model.BaseURL = old })
}

func newGoldenServer(t *testing.T, routes map[string]string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := routes[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)
	return server
}

func newGoldenCollector(t *testing.T, serverURL string) *colly.Collector {
	t.Helper()
	u, err := url.Parse(serverURL)
	if err != nil {
		t.Fatalf("parse server url: %v", err)
	}
	return colly.NewCollector(
		colly.AllowedDomains(u.Hostname()),
		colly.UserAgent("tilik-test"),
	)
}

func TestGoldenDetailPages(t *testing.T) {
	routes := map[string]string{
		"/testkab/lelang/1001/pengumumanlelang": loadGoldenFixture(t, "detail_tender.html"),
		"/testkab/nontender/1101/pengumumanpl":  loadGoldenFixture(t, "detail_nontender.html"),
		"/testkab/pencatatan/pengumumannonspk":  loadGoldenFixture(t, "detail_pencatatan.html"),
		"/testkab/swakelola/5001/pengumuman":    loadGoldenFixture(t, "detail_swakelola.html"),
	}
	server := newGoldenServer(t, routes)
	withGoldenBaseURL(t, server)

	s := &SPSEScraper{Client: server.Client()}
	ctx := ScrapeContext{Pemda: "testkab", Year: "2025", IngestionID: "ing1"}

	scrape := func(t *testing.T, cfg category.ScraperConfig, id, status string) model.Paket {
		t.Helper()
		c := newGoldenCollector(t, server.URL)
		results := s.ScrapeDetails(ctx, c, []model.DTRow{{ID: id, Status: status}}, cfg)
		if len(results) != 1 {
			t.Fatalf("ScrapeDetails(%s) returned %d results, want 1", cfg.Category, len(results))
		}
		return results[0]
	}

	t.Run("tender", func(t *testing.T) {
		p := scrape(t, category.TenderConfig(), "1001", "Tender Sudah Selesai")

		if p.Kategori != "tender" || p.Kode != "1001" || p.Status != "Tender Sudah Selesai" {
			t.Fatalf("identity = (%q, %q, %q)", p.Kategori, p.Kode, p.Status)
		}
		if p.Nama != "Pengadaan Contoh A" || p.TanggalPembuatan != "23 Juli 2025" {
			t.Fatalf("nama/tanggal = (%q, %q)", p.Nama, p.TanggalPembuatan)
		}
		if p.Instansi != "Kab. Contoh" || p.Satker != "Dinas Contoh" || p.Tahun != "APBD 2025" {
			t.Fatalf("instansi/satker/tahun = (%q, %q, %q)", p.Instansi, p.Satker, p.Tahun)
		}
		if p.Pagu != 100000000 {
			t.Fatalf("pagu = %d, want 100000000", p.Pagu)
		}
		if p.Tender == nil {
			t.Fatal("Tender detail is nil")
		}
		if p.Tender.HPS != 95000000 || p.Tender.JenisPengadaan != "Pekerjaan Konstruksi" ||
			p.Tender.MetodePengadaan != "Tender" || p.Tender.ReverseAuction != "Tidak" {
			t.Fatalf("tender detail = %+v", p.Tender)
		}
		if p.Tender.JenisKontrak != "Lumpsum" || p.Tender.Lokasi != "Kab. Contoh" ||
			p.Tender.KualifikasiUsaha != "Kecil" || p.Tender.Peserta != "2" {
			t.Fatalf("tender detail = %+v", p.Tender)
		}
		if p.RUP.Kode != "2001" || p.RUP.Nama != "RUP Contoh A" || p.RUP.SumberDana != "APBD" {
			t.Fatalf("rup = %+v", p.RUP)
		}
		if p.UraianPDFURL != "/dl/1001.pdf" {
			t.Fatalf("uraian pdf url = %q", p.UraianPDFURL)
		}
		if !strings.HasSuffix(p.URL, "/testkab/lelang/1001/pengumumanlelang") {
			t.Fatalf("paket url = %q", p.URL)
		}
	})

	t.Run("nontender", func(t *testing.T) {
		p := scrape(t, category.NonTenderConfig(), "1101", "Paket Sudah Selesai")

		if p.Kategori != "nontender" || p.Kode != "1101" || p.Nama != "Pengadaan Contoh N1" {
			t.Fatalf("identity = (%q, %q, %q)", p.Kategori, p.Kode, p.Nama)
		}
		if p.Pagu != 10000000 || p.RUP.Kode != "2101" || p.RUP.Nama != "RUP Contoh N1" {
			t.Fatalf("pagu/rup = %d / %+v", p.Pagu, p.RUP)
		}
		if p.UraianPDFURL != "/dl/1101.pdf" {
			t.Fatalf("uraian pdf url = %q", p.UraianPDFURL)
		}
		if p.NonTender == nil {
			t.Fatal("NonTender detail is nil")
		}
		if p.NonTender.HPS != 9000000 || p.NonTender.JenisPengadaan != "Barang" ||
			p.NonTender.MetodePengadaan != "Pengadaan Langsung" || p.NonTender.OAP != "0" {
			t.Fatalf("nontender detail = %+v", p.NonTender)
		}
		if p.NonTender.JenisKontrak != "Lumpsum" || p.NonTender.Lokasi != "Kab. Contoh" ||
			p.NonTender.Peserta != "1" {
			t.Fatalf("nontender detail = %+v", p.NonTender)
		}
	})

	t.Run("pencatatan", func(t *testing.T) {
		p := scrape(t, category.PencatatanConfig(), "3001", "Paket Sudah Selesai")

		if p.Kategori != "pencatatan" || p.Kode != "3001" || p.Nama != "Pengadaan Contoh P" {
			t.Fatalf("identity = (%q, %q, %q)", p.Kategori, p.Kode, p.Nama)
		}
		if p.Tahun != "APBD 2025" || p.Pagu != 50000000 || p.RUP.Kode != "4001" {
			t.Fatalf("tahun/pagu/rup = %q / %d / %+v", p.Tahun, p.Pagu, p.RUP)
		}
		if p.Pencatatan == nil {
			t.Fatal("Pencatatan detail is nil")
		}
		if p.Pencatatan.JenisPengadaan != "Jasa Lainnya" || p.Pencatatan.MetodePengadaan != "Pengadaan Langsung" {
			t.Fatalf("pencatatan detail = %+v", p.Pencatatan)
		}
	})

	t.Run("swakelola", func(t *testing.T) {
		p := scrape(t, category.SwakelolaConfig(), "5001", "Paket Sudah Selesai")

		if p.Kategori != "swakelola" || p.Kode != "5001" || p.Nama != "Kegiatan Contoh S" {
			t.Fatalf("identity = (%q, %q, %q)", p.Kategori, p.Kode, p.Nama)
		}
		if p.Tahun != "APBD 2025" || p.Pagu != 25000000 || p.RUP.Kode != "6001" {
			t.Fatalf("tahun/pagu/rup = %q / %d / %+v", p.Tahun, p.Pagu, p.RUP)
		}
		if p.Swakelola == nil {
			t.Fatal("Swakelola detail is nil")
		}
	})
}

func TestGoldenPesertaAndEvaluasiPages(t *testing.T) {
	routes := map[string]string{
		"/testkab/lelang/1001/peserta": loadGoldenFixture(t, "peserta_tender.html"),
		"/testkab/evaluasi/1001/hasil": loadGoldenFixture(t, "hasil_tender.html"),
	}
	server := newGoldenServer(t, routes)
	withGoldenBaseURL(t, server)

	s := &SPSEScraper{Client: server.Client()}
	ctx := ScrapeContext{Pemda: "testkab", Year: "2025", IngestionID: "ing1"}

	peserta, evaluasi := s.scrapePesertaHasil(ctx, category.TenderConfig(), []string{"1001"})

	gotPeserta := peserta["1001"]
	if len(gotPeserta) != 2 {
		t.Fatalf("peserta rows = %d, want 2", len(gotPeserta))
	}
	wantFirst := model.PesertaRow{
		Kategori:        "tender",
		KodePaket:       "1001",
		Urutan:          "1",
		Nama:            "PT Contoh Jaya",
		NPWP:            "00*7**2****32**0",
		HargaPenawaran:  3246448000,
		HargaTerkoreksi: 3100000000,
	}
	if gotPeserta[0] != wantFirst {
		t.Fatalf("peserta[0] = %+v, want %+v", gotPeserta[0], wantFirst)
	}
	if gotPeserta[1].Nama != "CV Contoh Mandiri" || gotPeserta[1].NPWP != "11*1**1****11**1" {
		t.Fatalf("peserta[1] = %+v", gotPeserta[1])
	}
	if gotPeserta[1].HargaPenawaran != 3300000000 || gotPeserta[1].HargaTerkoreksi != 3250000000 {
		t.Fatalf("peserta[1] prices = %+v", gotPeserta[1])
	}

	gotEvaluasi := evaluasi["1001"]
	if len(gotEvaluasi) != 1 {
		t.Fatalf("evaluasi rows = %d, want 1", len(gotEvaluasi))
	}
	wantEval := model.EvaluasiRow{
		Kategori:        "tender",
		KodePaket:       "1001",
		Urutan:          "1",
		Nama:            "PT Contoh Jaya",
		NPWP:            "00*7**2****32**0",
		HargaPenawaran:  3246448000,
		HargaTerkoreksi: 3100000000,
		Alasan:          "Lulus evaluasi administrasi",
		RawCells:        "1 | PT Contoh Jaya | 00*7**2****32**0 | Rp. 3.246.448.000,00 | Rp. 3.100.000.000,00 | Lulus evaluasi administrasi",
	}
	if gotEvaluasi[0] != wantEval {
		t.Fatalf("evaluasi[0] = %+v, want %+v", gotEvaluasi[0], wantEval)
	}
}

func TestGoldenKontrakPage(t *testing.T) {
	const path = "/testkab/evaluasi/1001/pemenangberkontrak"
	server := newGoldenServer(t, map[string]string{
		path: loadGoldenFixture(t, "kontrak_tender.html"),
	})
	withGoldenBaseURL(t, server)

	s := &SPSEScraper{Client: server.Client()}
	c := newGoldenCollector(t, server.URL)
	kontrak := s.CaptureKontrak(c, category.TenderConfig())

	if err := c.Visit(server.URL + path); err != nil {
		t.Fatalf("visit kontrak page: %v", err)
	}

	got, ok := kontrak["1001"]
	if !ok {
		t.Fatalf("kontrak[1001] missing, got %v", kontrak)
	}
	if got.Nama != "PT Contoh Jaya" || got.Alamat != "Jl. Contoh No. 1" || got.NPWP != "00.000.000.0-000.000" {
		t.Fatalf("kontrak identity = %+v", got)
	}
	if got.HargaKontrak != 3246448000 || got.NilaiPDN != 3000000000 || got.NilaiUMK != 100000000 {
		t.Fatalf("kontrak amounts = %+v", got)
	}
}

func TestGoldenRealisasiPage(t *testing.T) {
	server := newGoldenServer(t, map[string]string{
		"/testkab/pencatatan/pengumumannonspkpemenang": loadGoldenFixture(t, "realisasi_pencatatan.html"),
	})
	withGoldenBaseURL(t, server)

	s := &SPSEScraper{Client: server.Client()}
	ctx := ScrapeContext{Pemda: "testkab", Year: "2025", IngestionID: "ing1"}
	c := newGoldenCollector(t, server.URL)

	got := s.ScrapeRealisasi(ctx, c, []string{"3001"}, category.PencatatanConfig())
	rows := got["3001"]
	if len(rows) != 2 {
		t.Fatalf("realisasi rows = %d, want 2 (%v)", len(rows), got)
	}
	if rows[0].Jenis != "Arah 12.262.540" || rows[0].Nilai != "Rp. 12.262.540,00" ||
		rows[0].Tanggal.Format("2006-01-02") != "2024-12-31" {
		t.Fatalf("realisasi[0] = %+v", rows[0])
	}
	if rows[1].Jenis != "Arah des 2" || rows[1].Nilai != "Rp. 4.996.253,00" ||
		rows[1].Tanggal.Format("2006-01-02") != "2025-12-24" {
		t.Fatalf("realisasi[1] = %+v", rows[1])
	}
}
