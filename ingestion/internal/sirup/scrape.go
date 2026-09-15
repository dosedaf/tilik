package sirup

import (
	"time"

	"ingestion/internal/sirup/model"
	"ingestion/util"
)

func (s *SIRUPScraper) Scrape(pemdas []string, years []string) error {
	filters, err := s.FetchPemdaFilters()
	if err != nil {
		util.PrintVerbose("[sirup] FATAL: %v", err)
		return err
	}

	util.PrintVerbose("[sirup] resolved %d pemda filters", len(filters))

	for _, pemda := range pemdas {
		f, ok := filters[pemda]
		if !ok {
			util.PrintVerbose("[sirup] no filter match for pemda %s, skipping", pemda)
			continue
		}

		util.PrintVerbose("[sirup] %s -> kldi=%s lokasi=%s", pemda, f.KldiID, f.LokasiID)

		for _, year := range years {
			ctx := ScrapeContext{
				Pemda:       pemda,
				Year:        year,
				IngestionID: time.Now().Format("2006-01-02_150405"),
			}

			if err := s.scrapePemdaYear(ctx, f); err != nil {
				util.PrintVerbose("[sirup/%s/%s] failed: %v", pemda, year, err)
				return err
			}
		}
	}

	return nil
}

func (s *SIRUPScraper) scrapePemdaYear(ctx ScrapeContext, f model.PemdaFilter) error {
	penyedia, err := s.scrapePenyedia(ctx.Year, f)
	if err != nil {
		return err
	}

	if err := s.ExportPenyedia(ctx, penyedia); err != nil {
		return err
	}

	swakelola, err := s.scrapeSwakelola(ctx.Year, f)
	if err != nil {
		return err
	}

	return s.ExportSwakelola(ctx, swakelola)
}

func (s *SIRUPScraper) scrapePenyedia(year string, f model.PemdaFilter) ([]model.PaketPenyedia, error) {
	var all []model.PaketPenyedia

	total := -1

	for start := 0; total == -1 || start < total; start += pageSize {
		resp, err := s.searchPenyedia(year, f, start)
		if err != nil {
			return nil, err
		}

		total = resp.RecordsFiltered
		all = append(all, resp.Data...)

		util.PrintVerbose("[sirup/penyedia/%s] fetched %d/%d", year, len(all), total)

		if len(resp.Data) == 0 {
			break
		}
	}

	return all, nil
}

func (s *SIRUPScraper) scrapeSwakelola(year string, f model.PemdaFilter) ([]model.PaketSwakelola, error) {
	var all []model.PaketSwakelola

	total := -1

	for start := 0; total == -1 || start < total; start += pageSize {
		resp, err := s.searchSwakelola(year, f, start)
		if err != nil {
			return nil, err
		}

		total = resp.RecordsFiltered
		all = append(all, resp.Data...)

		util.PrintVerbose("[sirup/swakelola/%s] fetched %d/%d", year, len(all), total)

		if len(resp.Data) == 0 {
			break
		}
	}

	return all, nil
}
