package category

import (
	"net/url"
	"testing"
)

func TestExtractKode(t *testing.T) {
	cases := []struct {
		name   string
		rawURL string
		prefix string
		want   string
	}{
		{
			name:   "prefix present with trailing segments",
			rawURL: "https://spse.inaproc.id/wonogirikab/lelang/12345/pengumumanlelang",
			prefix: "/lelang/",
			want:   "12345",
		},
		{
			name:   "prefix present at end of path",
			rawURL: "https://spse.inaproc.id/wonogirikab/lelang/12345",
			prefix: "/lelang/",
			want:   "12345",
		},
		{
			name:   "prefix present but kode empty",
			rawURL: "https://spse.inaproc.id/wonogirikab/lelang/",
			prefix: "/lelang/",
			want:   "",
		},
		{
			name:   "prefix absent",
			rawURL: "https://spse.inaproc.id/wonogirikab/nontender/12345/pengumumanpl",
			prefix: "/lelang/",
			want:   "",
		},
		{
			name:   "evaluasi prefix",
			rawURL: "https://spse.inaproc.id/wonogirikab/evaluasi/1001/pemenangberkontrak",
			prefix: "/evaluasi/",
			want:   "1001",
		},
		{
			name:   "path with query keeps path extraction",
			rawURL: "https://spse.inaproc.id/wonogirikab/lelang/777/pengumumanlelang?x=1",
			prefix: "/lelang/",
			want:   "777",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u, err := url.Parse(tc.rawURL)
			if err != nil {
				t.Fatalf("url.Parse(%q) error: %v", tc.rawURL, err)
			}

			got := extractKode(u, tc.prefix)
			if got != tc.want {
				t.Fatalf("extractKode(%q, %q) = %q, want %q", tc.rawURL, tc.prefix, got, tc.want)
			}
		})
	}
}
