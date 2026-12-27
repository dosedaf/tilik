package util

import (
	"reflect"
	"testing"
)

func TestSplitNumbers(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []int64
	}{
		{name: "empty", in: "", want: nil},
		{name: "plain number", in: "55000000", want: []int64{55000000}},
		{name: "rupiah with dots and cents", in: "Rp. 3.246.448.000,00", want: []int64{3246448000}},
		{name: "two amounts", in: "Rp 444.705.000,00 / Rp. 444.000.000,00", want: []int64{444705000, 444000000}},
		{name: "malformed tokens are ignored", in: "abc", want: nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := SplitNumbers(tc.in)
			if err != nil {
				t.Fatalf("SplitNumbers(%q) returned error: %v", tc.in, err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("SplitNumbers(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}
