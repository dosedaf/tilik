package sirup

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"runtime"
	"strconv"

	"ingestion/internal/sirup/model"
	"ingestion/util"
)

func (s *SIRUPScraper) ExportPenyedia(ctx ScrapeContext, data []model.PaketPenyedia) error {
	if len(data) == 0 {
		util.PrintVerbose("[sirup/penyedia/%s/%s] no data to export", ctx.Pemda, ctx.Year)
		return nil
	}

	headers := []string{
		"Kode Paket RUP",
		"Nama Paket",
		"K/L/PD",
		"Satuan Kerja",
		"Lokasi",
		"Nilai Pagu",
		"Jenis Pengadaan",
		"Metode Pengadaan",
		"Sumber Dana",
		"Bulan",
		"Pemilihan",
		"PDN",
		"UMK",
		"PDS",
		"ID KLDI",
		"ID Satker",
		"ID Lokasi",
		"ID Jenis Pengadaan",
		"ID Metode",
	}

	records := make([][]string, 0, len(data))

	for _, d := range data {
		records = append(records, []string{
			strconv.FormatInt(d.ID, 10),
			d.Paket,
			d.Kldi,
			d.SatuanKerja,
			d.Lokasi,
			strconv.FormatInt(d.Pagu, 10),
			d.JenisPengadaan,
			d.Metode,
			d.SumberDana,
			strconv.Itoa(d.IDBulan),
			d.Pemilihan,
			strconv.FormatBool(d.IsPDN),
			strconv.FormatBool(d.IsUMK),
			strconv.FormatBool(d.PDS),
			d.IDKldi,
			strconv.FormatInt(d.IDSatker, 10),
			d.IDsLokasi,
			strconv.Itoa(d.IDJenisPengadaan),
			strconv.Itoa(d.IDMetode),
		})
	}

	return writeCSV(ctx, "paketpenyedia.csv", headers, records)
}

func (s *SIRUPScraper) ExportSwakelola(ctx ScrapeContext, data []model.PaketSwakelola) error {
	if len(data) == 0 {
		util.PrintVerbose("[sirup/swakelola/%s/%s] no data to export", ctx.Pemda, ctx.Year)
		return nil
	}

	headers := []string{
		"Kode Paket RUP",
		"Nama Paket",
		"Kegiatan",
		"K/L/PD",
		"Satuan Kerja",
		"Lokasi",
		"Nilai Pagu",
		"Tipe",
		"Sumber Dana",
		"Bulan",
		"Pemilihan",
		"ID KLDI",
		"ID Satker",
		"ID Lokasi",
	}

	records := make([][]string, 0, len(data))

	for _, d := range data {
		records = append(records, []string{
			strconv.FormatInt(d.ID, 10),
			d.Paket,
			d.Kegiatan,
			d.Kldi,
			d.SatuanKerja,
			d.Lokasi,
			strconv.FormatInt(d.Pagu, 10),
			strconv.Itoa(d.Tipe),
			d.SumberDana,
			strconv.Itoa(d.IDBulan),
			d.Pemilihan,
			d.IDKldi,
			strconv.FormatInt(d.IDSatker, 10),
			d.IDsLokasi,
		})
	}

	return writeCSV(ctx, "paketswakelola.csv", headers, records)
}

func writeCSV(ctx ScrapeContext, filename string, headers []string, records [][]string) error {
	targetDir := filepath.Join(
		dataRoot(),
		"sirup",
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

	util.PrintVerbose("[sirup] exported %d records to %s", len(records), path)

	return nil
}

func dataRoot() string {
	_, thisFile, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(thisFile), "..", "..", "..", "data")
}
