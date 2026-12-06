package sysmon

import (
	"slices"
	"testing"
)

func TestRing(t *testing.T) {
	tests := []struct {
		name string
		cap  int
		push []int
		want []int
	}{
		{"vacío", 3, nil, []int{}},
		{"sin llenar", 3, []int{1, 2}, []int{1, 2}},
		{"justo lleno", 3, []int{1, 2, 3}, []int{1, 2, 3}},
		{"desborda una vez", 3, []int{1, 2, 3, 4}, []int{2, 3, 4}},
		{"da varias vueltas", 3, []int{1, 2, 3, 4, 5, 6, 7, 8}, []int{6, 7, 8}},
		{"capacidad inválida se corrige", 0, []int{1, 2}, []int{2}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := NewRing[int](tc.cap)
			for _, v := range tc.push {
				r.Push(v)
			}
			if got := r.Slice(); !slices.Equal(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRingSliceIsCopy(t *testing.T) {
	r := NewRing[int](2)
	r.Push(1)
	s := r.Slice()
	s[0] = 99
	if r.Slice()[0] != 1 {
		t.Fatal("Slice debe devolver una copia")
	}
}
