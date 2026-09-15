package sirup

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"

	"ingestion/internal/sirup/model"
	"ingestion/util"
)

type ScrapeContext struct {
	Pemda       string
	Year        string
	IngestionID string
}

func (s *SIRUPScraper) FetchPemdaFilters() (map[string]model.PemdaFilter, error) {
	body, err := s.getIndexPage()
	if err != nil {
		return nil, err
	}

	kldiNames := extractLabeledIDs(body, `for="kldi-mod(\d+)"[^>]*>([^<]+)<`)
	lokasiNames := extractLabeledIDs(body, `for="lokasi-mod(\d+)"[^>]*>([^<]+)<`)

	if len(kldiNames) == 0 || len(lokasiNames) == 0 {
		return nil, fmt.Errorf("kldi/lokasi lists not found in index page (kldi=%d, lokasi=%d)", len(kldiNames), len(lokasiNames))
	}

	kldiIDByName := make(map[string]string)
	for id, name := range kldiNames {
		kldiIDByName[normalizeName(name)] = id
	}

	lokasiIDByName := make(map[string]string)
	for id, name := range lokasiNames {
		lokasiIDByName[normalizeName(name)] = id
	}

	filters := make(map[string]model.PemdaFilter)

	for slug, norm := range normalizeSlugs(kldiIDByName, lokasiIDByName) {
		filters[slug] = model.PemdaFilter{
			KldiID:   kldiIDByName[norm.kldi],
			LokasiID: lokasiIDByName[norm.lokasi],
		}
	}

	return filters, nil
}

func (s *SIRUPScraper) getIndexPage() (string, error) {
	reqURL := model.BaseURL + model.IndexPenyedia

	util.PrintVerbose("[sirup] GET %s", reqURL)

	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("User-Agent", model.UserAgent)

	resp, err := s.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	util.PrintVerbose("[sirup] HTTP/1.1 %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

func extractLabeledIDs(body string, pattern string) map[string]string {
	re := regexp.MustCompile(pattern)
	matches := re.FindAllStringSubmatch(body, -1)

	result := make(map[string]string)

	for _, m := range matches {
		if len(m) < 3 {
			continue
		}

		id := strings.TrimSpace(m[1])
		name := strings.TrimSpace(m[2])

		if id != "" && name != "" {
			result[id] = name
		}
	}

	return result
}

type normalizedNames struct {
	kldi   string
	lokasi string
}

func normalizeSlugs(kldiIDByName, lokasiIDByName map[string]string) map[string]normalizedNames {
	slugs := make(map[string]normalizedNames)

	seen := make(map[string]bool)

	for norm := range kldiIDByName {
		slug, lokasi, ok := slugFromKldiNorm(norm, lokasiIDByName)
		if !ok || seen[slug] {
			continue
		}

		seen[slug] = true
		slugs[slug] = normalizedNames{kldi: norm, lokasi: lokasi}
	}

	return slugs
}

func slugFromKldiNorm(kldiNorm string, lokasiIDByName map[string]string) (string, string, bool) {
	if strings.HasPrefix(kldiNorm, "kab") {
		base := strings.TrimPrefix(kldiNorm, "kab")

		if _, ok := lokasiIDByName[base+"kab"]; ok {
			return base + "kab", base + "kab", true
		}
	}

	if strings.HasPrefix(kldiNorm, "kota") {
		base := strings.TrimPrefix(kldiNorm, "kota")

		if _, ok := lokasiIDByName[base+"kota"]; ok {
			return base + "kota", base + "kota", true
		}
	}

	return "", "", false
}

func normalizeName(s string) string {
	var b strings.Builder

	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}

	return b.String()
}
