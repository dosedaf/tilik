package model

import (
	"time"
)

const (
	BaseURL   = "https://spse.inaproc.id"
	UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
)

var ScrapeLimits = map[string]int{
	"tender":     -1,
	"nontender":  -1,
	"pencatatan": -1,
	"swakelola":  -1,
}

type CategoryPath struct {
	Portal     string
	Pengumuman string
	Peserta    string
	Pemenang   string
	PemenangBerkontrak string
	Realisasi string
	Hasil string
	Dt         string
}

var CategoryPaths = map[string]CategoryPath{
	"tender": {
		Portal:     "/lelang",
		Pengumuman: "/lelang/%s/pengumumanlelang",
		Peserta:    "/lelang/%s/peserta",
		Pemenang:   "/evaluasi/%s/pemenang",
		PemenangBerkontrak:   "/evaluasi/%s/pemenangberkontrak",
		Hasil:      "/evaluasi/%s/hasil",
		Dt:         "/dt/lelang",
	},

	"nontender": {
		Portal:     "/nontender",
		Pengumuman: "/nontender/%s/pengumumanpl",
		Peserta:    "/nontender/%s/peserta",
		Pemenang:   "/evaluasinontender/%s/pemenang",
		PemenangBerkontrak:   "/evaluasinontender/%s/pemenangberkontrak",
		Hasil:      "/evaluasinontender/%s/hasil",
		Dt:         "/dt/pl",
	},

	"pencatatan": {
		Portal:     "/pencatatan",
		Pengumuman: "/pencatatan/pengumumannonspk?id=%s",
		// https://spse.inaproc.id/slemankab/pencatatan/pengumumannonspkpemenang?id=10186219000
		PemenangBerkontrak:   "/pencatatan/pengumumannonspkpemenang?id=%s",
		Dt:         "/dt/nonspk",
	},

	"swakelola": {
		Portal:     "/swakelola",
		Pengumuman: "/swakelola/%s/pengumuman",
		Peserta:    "",
		PemenangBerkontrak:   "/swakelola/pengumumanswakelolapelaksana/%s",
		Dt:         "/dt/swakelola",
	},
}

type DTResponse struct {
	Draw            interface{}     `json:"draw"`
	RecordsTotal    int             `json:"recordsTotal"`
	RecordsFiltered int             `json:"recordsFiltered"`
	Data            [][]interface{} `json:"data"`
}

type DTRow struct {
	ID string
	Status string
}

type RUP struct {
	Kode string
	Nama string
	SumberDana string
}

type SyaratKualifikasi struct {
	Administrasi []string `json:"administrasi"`
	Teknis       []string `json:"teknis"`
}

type Paket struct {
	Kategori string
	Kode	string
	Nama string
	RUP RUP
	UraianSingkatPekerjaan string
	TanggalPembuatan string
	Instansi string
	Status string
	Satker string
	Tahun	string
	Pagu int64
	SumberDana string
	URL string

	Tender *TenderDetail
	NonTender *NonTenderDetail
	Pencatatan *PencatatanDetail
	Swakelola *SwakelolaDetail
	UraianPDFURL string
	Kontrak *KontrakDetail
}

type TenderDetail struct {
	JenisPengadaan	string
	MetodePengadaan string
	ReverseAuction string
	JenisKontrak string
	HPS int64
	Lokasi string
	KualifikasiUsaha string
	SyaratKualifikasi SyaratKualifikasi
	Peserta string
	Pemenang string
	PemenangBerkontrak string
}

type NonTenderDetail struct {
	JenisPengadaan	string
	MetodePengadaan string
	OAP string
	JenisKontrak string
	HPS int64
	Lokasi string
	SyaratKualifikasi SyaratKualifikasi
	Peserta string
	Pemenang string
	PemenangBerkontrak string
}

type PencatatanDetail struct {
	JenisPengadaan	string
	MetodePengadaan string
	PemenangBerkontrak []string
	Realisasi []Realisasi
}

type SwakelolaDetail struct {
	TipePelaksana string
	Pelaksana []Realisasi
	Realisasi []Realisasi
}

type Realisasi struct{
	Jenis string
	Nilai string
	Tanggal time.Time
}

type PesertaRow struct {
	Kategori string
	KodePaket string
	Urutan string
	Nama string
	NPWP string
	HargaPenawaran int64
	HargaTerkoreksi int64
}

type EvaluasiRow struct {
	Kategori string
	KodePaket string
	Urutan string
	Nama string
	NPWP string
	HargaPenawaran int64
	HargaTerkoreksi int64
	Alasan string
	RawCells string
}

type KontrakDetail struct {
	Nama string
	Alamat string
	NPWP string
	HargaKontrak int64
	NilaiPDN int64
	NilaiUMK int64
}
