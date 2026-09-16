package spse

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/gocolly/colly/v2"

	"ingestion/internal/spse/category"
	"ingestion/internal/spse/model"
	"ingestion/util"
)

var wsRegex = regexp.MustCompile(`\s+`)

func (s *SPSEScraper) CaptureKontrak(c *colly.Collector, cfg category.ScraperConfig) map[string]model.KontrakDetail {
	kontrak := make(map[string]model.KontrakDetail)
	var mu sync.Mutex

	c.OnHTML("html", func(e *colly.HTMLElement) {
		kode := cfg.ExtractEvaluasiKode(e.Request.URL)

		var headers []string
		var values []string
		headerSeen := false

		e.ForEach("table.table tr", func(_ int, row *colly.HTMLElement) {
			thText := strings.ToLower(wsRegex.ReplaceAllString(strings.TrimSpace(row.DOM.ChildrenFiltered("th").Text()), " "))

			if strings.Contains(thText, "harga kontrak") {
				headerSeen = true
				row.DOM.ChildrenFiltered("th").Each(func(_ int, sel *goquery.Selection) {
					headers = append(headers, strings.ToLower(wsRegex.ReplaceAllString(strings.TrimSpace(sel.Text()), " ")))
				})
				return
			}

			if headerSeen && len(values) == 0 {
				row.DOM.ChildrenFiltered("td").Each(func(_ int, sel *goquery.Selection) {
					values = append(values, strings.TrimSpace(sel.Text()))
				})
			}
		})

		if !headerSeen || len(values) == 0 {
			return
		}

		k := model.KontrakDetail{}

		for i, h := range headers {
			if i >= len(values) {
				break
			}

			val := values[i]

			switch {
			case strings.Contains(h, "nama pemenang"):
				k.Nama = val
			case strings.Contains(h, "alamat"):
				k.Alamat = val
			case h == "npwp":
				k.NPWP = val
			case strings.Contains(h, "harga kontrak"):
				k.HargaKontrak = parseRp(val)
			case strings.Contains(h, "nilai pdn"):
				k.NilaiPDN = parseRp(val)
			case strings.Contains(h, "nilai umk"):
				k.NilaiUMK = parseRp(val)
			}
		}

		if k.Nama == "" && k.HargaKontrak == 0 {
			return
		}

		mu.Lock()
		kontrak[kode] = k
		mu.Unlock()
	})

	return kontrak
}

func parseRp(s string) int64 {
	nums, err := util.SplitNumbers(s)
	if err != nil || len(nums) == 0 {
		return 0
	}

	return nums[0]
}

func (s *SPSEScraper) CaptureDetails(
	ctx ScrapeContext,
	cfg category.ScraperConfig,
	ids []string,
	results []model.Paket,
	kontrak map[string]model.KontrakDetail,
) error {
	for i := range results {
		if k, ok := kontrak[results[i].Kode]; ok {
			k := k
			results[i].Kontrak = &k
		}
	}

	pesertaRows, evaluasiRows := s.scrapePesertaHasil(ctx, cfg, ids)

	if err := s.downloadUraianPDFs(ctx, results); err != nil {
		util.PrintVerbose("[%s] pdf download partial failure: %v", cfg.Category, err)
	}

	if err := s.exportPaketCSV(ctx, results); err != nil {
		return err
	}

	if err := s.exportPesertaCSV(ctx, cfg.Category, pesertaRows); err != nil {
		return err
	}

	return s.exportEvaluasiCSV(ctx, cfg.Category, evaluasiRows)
}

func (s *SPSEScraper) scrapePesertaHasil(
	ctx ScrapeContext,
	cfg category.ScraperConfig,
	ids []string,
) (map[string][]model.PesertaRow, map[string][]model.EvaluasiRow) {
	pesertaRows := make(map[string][]model.PesertaRow)
	evaluasiRows := make(map[string][]model.EvaluasiRow)

	if GetPath(cfg.Category, ctx.Pemda, "x", "peserta") == "" &&
		GetPath(cfg.Category, ctx.Pemda, "x", "hasil") == "" {
		return pesertaRows, evaluasiRows
	}

	cp := s.NewCollector(cfg.Category, ctx.Pemda)
	ch := s.NewCollector(cfg.Category, ctx.Pemda)
	var mu sync.Mutex

	cp.OnHTML("html", func(e *colly.HTMLElement) {
		kode := e.Request.Ctx.Get("ID")
		var rows []model.PesertaRow

		e.ForEach("table.table tr", func(_ int, row *colly.HTMLElement) {
			texts := rowCells(row)
			if len(texts) < 3 || !isNumeric(texts[0]) {
				return
			}

			pr := model.PesertaRow{
				Kategori:  cfg.Category,
				KodePaket: kode,
				Urutan:    texts[0],
				Nama:      texts[1],
			}

			for _, t := range texts[2:] {
				if strings.Contains(t, "*") && pr.NPWP == "" {
					pr.NPWP = t
					continue
				}

				if strings.HasPrefix(t, "Rp") && pr.HargaPenawaran == 0 {
					if nums, err := util.SplitNumbers(t); err == nil && len(nums) > 0 {
						pr.HargaPenawaran = nums[0]
					}
					continue
				}

				if strings.HasPrefix(t, "Rp") && pr.HargaPenawaran != 0 && pr.HargaTerkoreksi == 0 {
					if nums, err := util.SplitNumbers(t); err == nil && len(nums) > 0 {
						pr.HargaTerkoreksi = nums[0]
					}
				}
			}

			rows = append(rows, pr)
		})

		mu.Lock()
		pesertaRows[kode] = rows
		mu.Unlock()
	})

	ch.OnHTML("html", func(e *colly.HTMLElement) {
		kode := e.Request.Ctx.Get("ID")
		var rows []model.EvaluasiRow

		e.ForEach("table.table tr", func(_ int, row *colly.HTMLElement) {
			texts := rowCells(row)
			if len(texts) < 3 || !isNumeric(texts[0]) {
				return
			}

			ev := model.EvaluasiRow{
				Kategori:  cfg.Category,
				KodePaket: kode,
				Urutan:    texts[0],
				Nama:      texts[1],
				RawCells:  strings.Join(texts, " | "),
			}

			var reasons []string

			for _, t := range texts[2:] {
				if strings.Contains(t, "*") && ev.NPWP == "" {
					ev.NPWP = t
					continue
				}

				if strings.HasPrefix(t, "Rp") {
					nums, err := util.SplitNumbers(t)
					if err == nil && len(nums) > 0 {
						if ev.HargaPenawaran == 0 {
							ev.HargaPenawaran = nums[0]
						} else if ev.HargaTerkoreksi == 0 {
							ev.HargaTerkoreksi = nums[0]
						}
					}
					continue
				}

				if len(t) > 5 {
					reasons = append(reasons, t)
				}
			}

			ev.Alasan = strings.Join(reasons, " | ")
			rows = append(rows, ev)
		})

		mu.Lock()
		evaluasiRows[kode] = rows
		mu.Unlock()
	})

	cp.OnError(func(r *colly.Response, err error) {
		util.PrintVerbose("[%s] peserta page error: %v", cfg.Category, err)
	})

	ch.OnError(func(r *colly.Response, err error) {
		util.PrintVerbose("[%s] hasil page error: %v", cfg.Category, err)
	})

	for _, id := range ids {
		if pesertaURL := GetPath(cfg.Category, ctx.Pemda, id, "peserta"); pesertaURL != "" {
			reqCtx := colly.NewContext()
			reqCtx.Put("ID", id)
			if err := cp.Request("GET", pesertaURL, nil, reqCtx, nil); err != nil {
				util.PrintVerbose("[%s] peserta visit failed %s: %v", cfg.Category, pesertaURL, err)
			}
		}

		if hasilURL := GetPath(cfg.Category, ctx.Pemda, id, "hasil"); hasilURL != "" {
			reqCtx := colly.NewContext()
			reqCtx.Put("ID", id)
			if err := ch.Request("GET", hasilURL, nil, reqCtx, nil); err != nil {
				util.PrintVerbose("[%s] hasil visit failed %s: %v", cfg.Category, hasilURL, err)
			}
		}
	}

	cp.Wait()
	ch.Wait()

	return pesertaRows, evaluasiRows
}

func rowCells(row *colly.HTMLElement) []string {
	cells := row.DOM.ChildrenFiltered("td")

	texts := make([]string, 0, cells.Length())
	cells.Each(func(_ int, c *goquery.Selection) {
		texts = append(texts, strings.TrimSpace(c.Text()))
	})

	return texts
}

func (s *SPSEScraper) downloadUraianPDFs(ctx ScrapeContext, results []model.Paket) error {
	var failed int

	for _, p := range results {
		if p.UraianPDFURL == "" {
			continue
		}

		pdfURL := p.UraianPDFURL
		if !strings.Contains(pdfURL, "://") {
			pdfURL = model.BaseURL + pdfURL
		}

		targetDir := filepath.Join(docsRoot(), ctx.Pemda, ctx.Year)
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			return err
		}

		path := filepath.Join(targetDir, p.Kode+".pdf")
		if _, err := os.Stat(path); err == nil {
			continue
		}

		req, err := http.NewRequest("GET", pdfURL, nil)
		if err != nil {
			failed++
			continue
		}

		req.Header.Set("User-Agent", model.UserAgent)
		req.Header.Set("Referer", p.URL)

		resp, err := s.Client.Do(req)
		if err != nil {
			failed++
			util.PrintVerbose("[pdf] %s failed: %v", p.Kode, err)
			continue
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			failed++
			util.PrintVerbose("[pdf] %s failed: HTTP %d", p.Kode, resp.StatusCode)
			continue
		}

		file, err := os.Create(path)
		if err != nil {
			resp.Body.Close()
			failed++
			continue
		}

		_, err = io.Copy(file, resp.Body)
		resp.Body.Close()
		file.Close()

		if err != nil {
			failed++
			os.Remove(path)
		}

		time.Sleep(100 * time.Millisecond)
	}

	if failed > 0 {
		return fmt.Errorf("%d pdf downloads failed", failed)
	}

	return nil
}

func docsRoot() string {
	_, thisFile, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(thisFile), "..", "..", "..", "data", "docs", "spse")
}

func isNumeric(s string) bool {
	if s == "" {
		return false
	}

	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}

	return true
}
