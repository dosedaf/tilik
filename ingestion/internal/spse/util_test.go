package spse

import (
	"testing"

	"ingestion/internal/spse/model"
)

func TestGetPath(t *testing.T) {
	base := model.BaseURL + "/wonogirikab"

	cases := []struct {
		name     string
		category string
		kode     string
		page     string
		want     string
	}{
		{name: "tender portal", category: "tender", page: "portal", want: base + "/lelang"},
		{name: "tender dt", category: "tender", page: "dt", want: base + "/dt/lelang"},
		{name: "tender pengumuman", category: "tender", kode: "123", page: "pengumuman", want: base + "/lelang/123/pengumumanlelang"},
		{name: "tender pengumuman empty kode", category: "tender", kode: "", page: "pengumuman", want: ""},
		{name: "tender peserta", category: "tender", kode: "123", page: "peserta", want: base + "/lelang/123/peserta"},
		{name: "tender pemenang", category: "tender", kode: "123", page: "pemenang", want: base + "/evaluasi/123/pemenang"},
		{name: "pencatatan pemenang berkontrak", category: "pencatatan", kode: "55", page: "pemenang_berkontrak", want: base + "/pencatatan/pengumumannonspkpemenang?id=55"},
		{name: "swakelola peserta missing path", category: "swakelola", kode: "123", page: "peserta", want: ""},
		{name: "swakelola realisasi missing page", category: "swakelola", kode: "123", page: "realisasi", want: ""},
		{name: "unknown category", category: "other", page: "portal", want: ""},
		{name: "unknown page", category: "tender", page: "unknown", want: ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := GetPath(tc.category, "wonogirikab", tc.kode, tc.page)
			if got != tc.want {
				t.Fatalf("GetPath(%q, %q, %q, %q) = %q, want %q", tc.category, "wonogirikab", tc.kode, tc.page, got, tc.want)
			}
		})
	}
}
