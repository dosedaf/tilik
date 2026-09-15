package sirup

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"time"

	"ingestion/internal/sirup/model"
	"ingestion/util"
)

const pageSize = 100

type SIRUPScraper struct {
	Client *http.Client
}

func NewSIRUPScraper() *SIRUPScraper {
	jar, err := cookiejar.New(nil)
	if err != nil {
		util.PrintVerbose("FATAL: %v", err)
		os.Exit(1)
	}

	client := &http.Client{
		Jar:     jar,
		Timeout: 60 * time.Second,
	}

	return &SIRUPScraper{
		Client: client,
	}
}

func (s *SIRUPScraper) searchPenyedia(year string, f model.PemdaFilter, start int) (model.PenyediaResponse, error) {
	params := baseParams(year, start)
	params.Set("jenisPengadaan", "")
	params.Set("metodePengadaan", "")
	params.Set("minPagu", "")
	params.Set("maxPagu", "")
	params.Set("bulan", "")
	params.Set("lokasi", f.LokasiID)
	params.Set("kldi", f.KldiID)
	params.Set("pdn", "")
	params.Set("ukm", "")

	body, err := s.doSearch(model.SearchPenyedia, params)
	if err != nil {
		return model.PenyediaResponse{}, err
	}

	var out model.PenyediaResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return model.PenyediaResponse{}, err
	}

	return out, nil
}

func (s *SIRUPScraper) searchSwakelola(year string, f model.PemdaFilter, start int) (model.SwakelolaResponse, error) {
	params := baseParams(year, start)
	params.Set("minPagu", "")
	params.Set("maxPagu", "")
	params.Set("bulan", "")
	params.Set("lokasi", f.LokasiID)
	params.Set("kldi", f.KldiID)
	params.Set("tipe", "")

	body, err := s.doSearch(model.SearchSwakelola, params)
	if err != nil {
		return model.SwakelolaResponse{}, err
	}

	var out model.SwakelolaResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return model.SwakelolaResponse{}, err
	}

	return out, nil
}

func baseParams(year string, start int) url.Values {
	params := url.Values{}
	params.Set("tahunAnggaran", year)
	params.Set("draw", "1")
	params.Set("start", fmt.Sprintf("%d", start))
	params.Set("length", fmt.Sprintf("%d", pageSize))
	params.Set("search[value]", "")
	params.Set("search[regex]", "false")
	params.Set("order[0][column]", "5")
	params.Set("order[0][dir]", "desc")
	params.Set("columns[0][data]", "0")
	params.Set("columns[0][name]", "")
	params.Set("columns[0][searchable]", "false")
	params.Set("columns[0][orderable]", "false")
	params.Set("columns[0][search][value]", "")
	params.Set("columns[0][search][regex]", "false")
	params.Set("columns[1][data]", "paket")
	params.Set("columns[1][name]", "")
	params.Set("columns[1][searchable]", "true")
	params.Set("columns[1][orderable]", "true")
	params.Set("columns[1][search][value]", "")
	params.Set("columns[1][search][regex]", "false")

	return params
}

func (s *SIRUPScraper) doSearch(path string, params url.Values) ([]byte, error) {
	reqURL := model.BaseURL + path + "?" + params.Encode()

	util.PrintVerbose("[sirup] GET %s", reqURL)

	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", model.UserAgent)
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("Referer", model.BaseURL+model.IndexPenyedia)

	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	util.PrintVerbose("[sirup] HTTP/1.1 %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("search failed: HTTP %d: %s", resp.StatusCode, truncate(body, 200))
	}

	if len(body) == 0 {
		return nil, fmt.Errorf("search returned empty body (missing DataTables params or session expired)")
	}

	return body, nil
}

func truncate(b []byte, n int) string {
	s := string(b)
	if len(s) > n {
		return s[:n]
	}

	return s
}
