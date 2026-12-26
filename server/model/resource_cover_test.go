package model

import (
	"slices"
	"testing"

	"gorm.io/gorm"
)

func coverTestImages(ids ...uint) []Image {
	images := make([]Image, len(ids))
	for i, id := range ids {
		images[i] = Image{Model: gorm.Model{ID: id}}
	}
	return images
}

func uintPointer(v uint) *uint { return &v }

func TestValidCoverCandidateIDsNormalizesAndFallsBack(t *testing.T) {
	tests := []struct {
		name     string
		resource Resource
		want     []uint
	}{
		{
			name: "valid candidates are deduplicated and kept in selection order",
			resource: Resource{
				Images:   coverTestImages(1, 2, 3),
				CoverID:  uintPointer(3),
				CoverIDs: []uint{2, 99, 1, 2},
			},
			want: []uint{2, 1},
		},
		{
			name: "legacy single cover still works",
			resource: Resource{
				Images:  coverTestImages(1, 2),
				CoverID: uintPointer(2),
			},
			want: []uint{2},
		},
		{
			name: "stale legacy cover is ignored",
			resource: Resource{
				Images:  coverTestImages(1, 2),
				CoverID: uintPointer(99),
			},
			want: []uint{},
		},
		{
			name: "no explicit cover uses implicit first-image fallback only on cards",
			resource: Resource{
				Images: coverTestImages(7, 8),
			},
			want: []uint{},
		},
		{
			name:     "resource without images has no candidates",
			resource: Resource{},
			want:     []uint{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.resource.ValidCoverCandidateIDs(); !slices.Equal(got, tt.want) {
				t.Fatalf("ValidCoverCandidateIDs() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestResourceToViewPicksRandomCandidateAndFallsBack(t *testing.T) {
	resource := Resource{
		Images:   coverTestImages(1, 2, 3),
		CoverID:  uintPointer(3),
		CoverIDs: []uint{1, 2},
	}
	seen := map[uint]int{}
	for i := 0; i < 200; i++ {
		view := resource.ToView()
		if view.Image == nil {
			t.Fatal("ToView returned no image")
		}
		if view.Image.ID != 1 && view.Image.ID != 2 {
			t.Fatalf("ToView selected %d, outside candidates [1 2]", view.Image.ID)
		}
		seen[view.Image.ID]++
	}
	if seen[1] == 0 || seen[2] == 0 {
		t.Fatalf("ToView did not randomize among candidates: counts=%v", seen)
	}

	legacy := Resource{Images: coverTestImages(1, 2, 3), CoverID: uintPointer(3)}
	for i := 0; i < 20; i++ {
		if view := legacy.ToView(); view.Image == nil || view.Image.ID != 3 {
			t.Fatalf("legacy ToView picked %v, want cover 3", view.Image)
		}
	}

	fallback := Resource{Images: coverTestImages(7, 8)}
	if view := fallback.ToView(); view.Image == nil || view.Image.ID != 7 {
		t.Fatalf("fallback ToView picked %v, want first image 7", view.Image)
	}

	empty := Resource{}
	if view := empty.ToView(); view.Image != nil {
		t.Fatalf("empty ToView returned image %v, want nil", view.Image)
	}
}

func TestResourceToDetailViewPicksRandomCandidateAndExposesChoices(t *testing.T) {
	resource := Resource{
		Images:   coverTestImages(1, 2, 3),
		CoverID:  uintPointer(3),
		CoverIDs: []uint{1, 3, 99, 1},
	}
	seen := map[uint]int{}
	for i := 0; i < 120; i++ {
		view := resource.ToDetailView()
		if !slices.Equal(view.CoverIDs, []uint{1, 3}) {
			t.Fatalf("ToDetailView CoverIDs = %v, want [1 3]", view.CoverIDs)
		}
		if view.CoverID == nil {
			t.Fatal("ToDetailView returned nil cover ID")
		}
		if *view.CoverID != 1 && *view.CoverID != 3 {
			t.Fatalf("ToDetailView selected %d, outside candidates [1 3]", *view.CoverID)
		}
		seen[*view.CoverID]++
	}
	if seen[1] == 0 || seen[3] == 0 {
		t.Fatalf("ToDetailView did not randomize among candidates: counts=%v", seen)
	}

	legacy := Resource{Images: coverTestImages(1, 2), CoverID: uintPointer(2)}
	view := legacy.ToDetailView()
	if view.CoverID == nil || *view.CoverID != 2 || !slices.Equal(view.CoverIDs, []uint{2}) {
		t.Fatalf("legacy ToDetailView got cover=%v candidates=%v", view.CoverID, view.CoverIDs)
	}

	withoutCoverResource := Resource{Images: coverTestImages(1, 2)}
	withoutCover := withoutCoverResource.ToDetailView()
	if withoutCover.CoverID != nil || len(withoutCover.CoverIDs) != 0 {
		t.Fatalf("no-cover ToDetailView got cover=%v candidates=%v", withoutCover.CoverID, withoutCover.CoverIDs)
	}
}
