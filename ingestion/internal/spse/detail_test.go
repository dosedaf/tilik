package spse

import (
	"reflect"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/gocolly/colly/v2"
)

func TestParseRp(t *testing.T) {
	cases := []struct {
		in   string
		want int64
	}{
		{in: "Rp. 3.246.448.000,00", want: 3246448000},
		{in: "Rp. 500.000", want: 500000},
		{in: "Rp 444.705.000,00 / Rp. 444.000.000,00", want: 444705000},
		{in: "55000000", want: 55000000},
		{in: "", want: 0},
		{in: "abc", want: 0},
	}

	for _, tc := range cases {
		if got := parseRp(tc.in); got != tc.want {
			t.Fatalf("parseRp(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestIsNumeric(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{in: "1", want: true},
		{in: "00123", want: true},
		{in: "", want: false},
		{in: "1.5", want: false},
		{in: "12 ", want: false},
		{in: "abc", want: false},
		{in: "-1", want: false},
	}

	for _, tc := range cases {
		if got := isNumeric(tc.in); got != tc.want {
			t.Fatalf("isNumeric(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestRowCells(t *testing.T) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(
		`<table><tr><td> 1 </td><td><b>PT</b> Contoh</td><td> Rp. 1.000,00 </td><td></td></tr></table>`,
	))
	if err != nil {
		t.Fatalf("parse html: %v", err)
	}

	row := &colly.HTMLElement{DOM: doc.Find("tr")}
	got := rowCells(row)
	want := []string{"1", "PT Contoh", "Rp. 1.000,00", ""}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("rowCells() = %#v, want %#v", got, want)
	}
}
