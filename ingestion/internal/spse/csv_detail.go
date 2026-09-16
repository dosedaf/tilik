package spse

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"ingestion/internal/spse/model"
	"ingestion/util"
)

func (s *SPSEScraper) exportPaketCSV(ctx ScrapeContext, data []model.Paket) error {
	if len(data) == 0 {
		util.PrintVerbose("[%s] no paket detail rows to export", ctx.Pemda)
		return nil
	}

	headers := []string{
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
	}

	records := make([][]string, 0, len(data))

	for _, d := range data {
		records = append(records, unifiedPaketRow(d))
	}

	return writeDetailCSV(ctx, fmt.Sprintf("paket_%s.csv", data[0].Kategori), headers, records)
}

func unifiedPaketRow(d model.Paket) []string {
	jenis, metode, reverseAuction, oap, jenisKontrak, lokasi, kualifikasi, peserta := "", "", "", "", "", "", "", ""
	var hps int64
	pemenang, pemenangBerkontrak := "", ""

	switch d.Kategori {
	case "tender":
		if d.Tender != nil {
			jenis = d.Tender.JenisPengadaan
			metode = d.Tender.MetodePengadaan
			reverseAuction = d.Tender.ReverseAuction
			jenisKontrak = d.Tender.JenisKontrak
			lokasi = d.Tender.Lokasi
			kualifikasi = d.Tender.KualifikasiUsaha
			peserta = d.Tender.Peserta
			hps = d.Tender.HPS
			pemenang = d.Tender.Pemenang
			pemenangBerkontrak = d.Tender.PemenangBerkontrak
		}
	case "nontender":
		if d.NonTender != nil {
			jenis = d.NonTender.JenisPengadaan
			metode = d.NonTender.MetodePengadaan
			oap = d.NonTender.OAP
			jenisKontrak = d.NonTender.JenisKontrak
			lokasi = d.NonTender.Lokasi
			peserta = d.NonTender.Peserta
			hps = d.NonTender.HPS
			pemenang = d.NonTender.Pemenang
			pemenangBerkontrak = d.NonTender.PemenangBerkontrak
		}
	case "pencatatan":
		if d.Pencatatan != nil {
			jenis = d.Pencatatan.JenisPengadaan
			metode = d.Pencatatan.MetodePengadaan
		}
	}

	kontrak := d.Kontrak
	var nilaiKontrak, nilaiPDN, nilaiUMK, npwpPemenang, alamatPemenang string
	if kontrak != nil {
		nilaiKontrak = strconv.FormatInt(kontrak.HargaKontrak, 10)
		nilaiPDN = strconv.FormatInt(kontrak.NilaiPDN, 10)
		nilaiUMK = strconv.FormatInt(kontrak.NilaiUMK, 10)
		npwpPemenang = kontrak.NPWP
		alamatPemenang = kontrak.Alamat

		if pemenang == "" {
			pemenang = kontrak.Nama
		}
	}

	return []string{
		d.Kategori,
		d.Kode,
		d.Nama,
		d.RUP.Kode,
		d.RUP.Nama,
		d.RUP.SumberDana,
		d.TanggalPembuatan,
		d.Tahun,
		d.Instansi,
		d.Satker,
		d.Status,
		jenis,
		metode,
		reverseAuction,
		oap,
		jenisKontrak,
		lokasi,
		kualifikasi,
		peserta,
		strconv.FormatInt(d.Pagu, 10),
		strconv.FormatInt(hps, 10),
		pemenang,
		pemenangBerkontrak,
		nilaiKontrak,
		nilaiPDN,
		nilaiUMK,
		npwpPemenang,
		alamatPemenang,
		d.UraianPDFURL,
		d.URL,
	}
}

func (s *SPSEScraper) exportPesertaCSV(ctx ScrapeContext, category string, rows map[string][]model.PesertaRow) error {
	headers := []string{
		"kategori",
		"kode_paket",
		"urutan",
		"nama",
		"npwp",
		"harga_penawaran",
		"harga_terkoreksi",
	}

	records := make([][]string, 0)

	for kode, paketRows := range rows {
		for _, r := range paketRows {
			records = append(records, []string{
				r.Kategori,
				kode,
				r.Urutan,
				r.Nama,
				r.NPWP,
				strconv.FormatInt(r.HargaPenawaran, 10),
				strconv.FormatInt(r.HargaTerkoreksi, 10),
			})
		}
	}

	if len(records) == 0 {
		util.PrintVerbose("[%s] no peserta rows to export", ctx.Pemda)
		return nil
	}

	return writeDetailCSV(ctx, fmt.Sprintf("peserta_%s.csv", category), headers, records)
}

func (s *SPSEScraper) exportEvaluasiCSV(ctx ScrapeContext, category string, rows map[string][]model.EvaluasiRow) error {
	headers := []string{
		"kategori",
		"kode_paket",
		"urutan",
		"nama",
		"npwp",
		"harga_penawaran",
		"harga_terkoreksi",
		"alasan",
		"raw_cells",
	}

	records := make([][]string, 0)

	for kode, paketRows := range rows {
		for _, r := range paketRows {
			records = append(records, []string{
				r.Kategori,
				kode,
				r.Urutan,
				r.Nama,
				r.NPWP,
				strconv.FormatInt(r.HargaPenawaran, 10),
				strconv.FormatInt(r.HargaTerkoreksi, 10),
				r.Alasan,
				r.RawCells,
			})
		}
	}

	if len(records) == 0 {
		util.PrintVerbose("[%s] no evaluasi rows to export", ctx.Pemda)
		return nil
	}

	return writeDetailCSV(ctx, fmt.Sprintf("evaluasi_%s.csv", category), headers, records)
}

func writeDetailCSV(ctx ScrapeContext, filename string, headers []string, records [][]string) error {
	targetDir := filepath.Join(
		dataRoot(),
		"spse",
		ctx.Pemda,
		ctx.Year,
		ctx.IngestionID,
	)

	path := filepath.Join(targetDir, filename)

	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return err
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.Write(headers); err != nil {
		return err
	}

	for _, record := range records {
		if err := writer.Write(record); err != nil {
			return err
		}
	}

	util.PrintVerbose("[%s] exported %d records to %s", ctx.Pemda, len(records), path)

	return nil
}
