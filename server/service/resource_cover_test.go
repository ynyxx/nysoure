package service

import (
	"slices"
	"testing"
)

func TestNormalizeResourceCoverIDs(t *testing.T) {
	images := []uint{1, 2, 3}
	tests := []struct {
		name string
		in   []uint
		want []uint
	}{
		{name: "keeps order and removes duplicates", in: []uint{3, 1, 3, 2}, want: []uint{3, 1, 2}},
		{name: "drops images not attached to resource", in: []uint{99, 2, 0, 1}, want: []uint{2, 1}},
		{name: "all invalid becomes empty", in: []uint{99, 100}, want: []uint{}},
		{name: "nil becomes empty not null", in: nil, want: []uint{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalizeResourceCoverIDs(tt.in, images)
			if !slices.Equal(got, tt.want) {
				t.Fatalf("normalizeResourceCoverIDs(%v) = %v, want %v", tt.in, got, tt.want)
			}
			if got == nil {
				t.Fatal("normalized candidate list must be non-nil so it serializes as []")
			}
		})
	}
}
