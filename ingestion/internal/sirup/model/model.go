package model

var BaseURL = "https://sirup.inaproc.id"

const (
	UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"

	IndexPenyedia   = "/sirup/caripaketctr/index"
	SearchPenyedia  = "/sirup/caripaketctr/search"
	IndexSwakelola  = "/sirup/caripaketctr/index_s"
	SearchSwakelola = "/sirup/caripaketctr/search_s"
)

type PemdaFilter struct {
	KldiID   string
	LokasiID string
}

type PaketPenyedia struct {
	ID               int64  `json:"id"`
	Paket            string `json:"paket"`
	Kldi             string `json:"kldi"`
	SatuanKerja      string `json:"satuanKerja"`
	Lokasi           string `json:"lokasi"`
	Pagu             int64  `json:"pagu"`
	JenisPengadaan   string `json:"jenisPengadaan"`
	Metode           string `json:"metode"`
	SumberDana       string `json:"sumberDana"`
	IDBulan          int    `json:"idBulan"`
	Pemilihan        string `json:"pemilihan"`
	IsPDN            bool   `json:"isPDN"`
	IsUMK            bool   `json:"isUMK"`
	PDS              bool   `json:"pds"`
	IDKldi           string `json:"idKldi"`
	IDSatker         int64  `json:"idSatker"`
	IDsLokasi        string `json:"idsLokasi"`
	IDJenisPengadaan int    `json:"idJenisPengadaan"`
	IDMetode         int    `json:"idMetode"`
}

type PaketSwakelola struct {
	ID          int64  `json:"id"`
	Paket       string `json:"paket"`
	Kegiatan    string `json:"kegiatan"`
	Kldi        string `json:"kldi"`
	SatuanKerja string `json:"satuanKerja"`
	Lokasi      string `json:"lokasi"`
	Pagu        int64  `json:"pagu"`
	Tipe        int    `json:"tipe"`
	SumberDana  string `json:"sumberDana"`
	IDBulan     int    `json:"idBulan"`
	Pemilihan   string `json:"pemilihan"`
	IDKldi      string `json:"idKldi"`
	IDSatker    int64  `json:"idSatker"`
	IDsLokasi   string `json:"idsLokasi"`
}

type PenyediaResponse struct {
	Draw            int             `json:"draw"`
	RecordsTotal    int             `json:"recordsTotal"`
	RecordsFiltered int             `json:"recordsFiltered"`
	Data            []PaketPenyedia `json:"data"`
}

type SwakelolaResponse struct {
	Draw            int             `json:"draw"`
	RecordsTotal    int             `json:"recordsTotal"`
	RecordsFiltered int             `json:"recordsFiltered"`
	Data            []PaketSwakelola `json:"data"`
}
