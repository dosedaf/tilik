package sirup

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"ingestion/internal/sirup/model"
)

func TestExtractLabeledIDs(t *testing.T) {
	body := `<label for="kldi-mod12">KAB. WONOGIRI</label>
<label for="kldi-mod56"> KOTA SURAKARTA </label>
<label for="kldi-mod12">KAB. WONOGIRI DUPLICATE</label>
<label for="kldi-mod99"></label>
<label for="kldi-mod77">   </label>`

	got := extractLabeledIDs(body, `for="kldi-mod(\d+)"[^>]*>([^<]+)<`)
	want := map[string]string{
		"12": "KAB. WONOGIRI DUPLICATE",
		"56": "KOTA SURAKARTA",
	}

	if len(got) != len(want) {
		t.Fatalf("extractLabeledIDs returned %d entries (%v), want %d (%v)", len(got), got, len(want), want)
	}

	for id, name := range want {
		if got[id] != name {
			t.Fatalf("extractLabeledIDs[%q] = %q, want %q", id, got[id], name)
		}
	}
}

func TestNormalizeName(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{in: "KAB. WONOGIRI", want: "kabwonogiri"},
		{in: "Kota Surakarta", want: "kotasurakarta"},
		{in: "  KAB. BARITO KUALA (BARITO) ", want: "kabbaritokualabarito"},
		{in: "Kab. 123", want: "kab123"},
		{in: "", want: ""},
	}

	for _, tc := range cases {
		if got := normalizeName(tc.in); got != tc.want {
			t.Fatalf("normalizeName(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestSlugFromKldiNorm(t *testing.T) {
	lokasi := map[string]string{
		"wonogirikab":   "1",
		"surakartakota": "2",
	}

	cases := []struct {
		name     string
		kldiNorm string
		wantSlug string
		wantLoc  string
		wantOK   bool
	}{
		{
			name:     "kab match",
			kldiNorm: "kabwonogiri",
			wantSlug: "wonogirikab",
			wantLoc:  "wonogirikab",
			wantOK:   true,
		},
		{
			name:     "kota match",
			kldiNorm: "kotasurakarta",
			wantSlug: "surakartakota",
			wantLoc:  "surakartakota",
			wantOK:   true,
		},
		{
			name:     "unmatched kab",
			kldiNorm: "kabbandung",
			wantSlug: "",
			wantLoc:  "",
			wantOK:   false,
		},
		{
			name:     "unmatched kota",
			kldiNorm: "kotamedan",
			wantSlug: "",
			wantLoc:  "",
			wantOK:   false,
		},
		{
			name:     "missing kab or kota prefix",
			kldiNorm: "wonogirikab",
			wantSlug: "",
			wantLoc:  "",
			wantOK:   false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			slug, lok, ok := slugFromKldiNorm(tc.kldiNorm, lokasi)
			if ok != tc.wantOK || slug != tc.wantSlug || lok != tc.wantLoc {
				t.Fatalf(
					"slugFromKldiNorm(%q) = (%q, %q, %v), want (%q, %q, %v)",
					tc.kldiNorm, slug, lok, ok, tc.wantSlug, tc.wantLoc, tc.wantOK,
				)
			}
		})
	}
}

func TestFetchPemdaFiltersFromGoldenIndex(t *testing.T) {
	fixture, err := os.ReadFile(filepath.Join("testdata", "index_penyedia.html"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	var requestedPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestedPath = r.URL.Path
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(fixture)
	}))
	defer server.Close()

	oldBaseURL := model.BaseURL
	model.BaseURL = server.URL
	defer func() { model.BaseURL = oldBaseURL }()

	s := &SIRUPScraper{Client: server.Client()}
	filters, err := s.FetchPemdaFilters()
	if err != nil {
		t.Fatalf("FetchPemdaFilters() error: %v", err)
	}

	if requestedPath != model.IndexPenyedia {
		t.Fatalf("requested path = %q, want %q", requestedPath, model.IndexPenyedia)
	}

	want := map[string]model.PemdaFilter{
		"wonogirikab":   {KldiID: "12", LokasiID: "34"},
		"surakartakota": {KldiID: "56", LokasiID: "78"},
	}

	if len(filters) != len(want) {
		t.Fatalf("FetchPemdaFilters() = %v, want %v", filters, want)
	}

	for slug, expected := range want {
		got, ok := filters[slug]
		if !ok {
			t.Fatalf("missing filter for slug %q in %v", slug, filters)
		}
		if got != expected {
			t.Fatalf("filters[%q] = %+v, want %+v", slug, got, expected)
		}
	}
}
