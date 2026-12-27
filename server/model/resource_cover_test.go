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

func coverTestImageIDs(images []ImageView) []uint {
	ids := make([]uint, len(images))
	for i, image := range images {
		ids[i] = image.ID
	}
	return ids
}

func coverUintPointer(v uint) *uint { return &v }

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
				CoverID:  coverUintPointer(3),
				CoverIDs: []uint{2, 99, 1, 2},
			},
			want: []uint{2, 1},
		},
		{
			name: "legacy single cover still works",
			resource: Resource{
				Images:  coverTestImages(1, 2),
				CoverID: coverUintPointer(2),
			},
			want: []uint{2},
		},
		{
			name: "stale legacy cover is ignored",
			resource: Resource{
				Images:  coverTestImages(1, 2),
				CoverID: coverUintPointer(99),
			},
			want: []uint{},
		},
		{
			name: "no explicit cover has no candidates",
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

func TestResourceToViewReturnsCandidatesWithoutRandomizing(t *testing.T) {
	resource := Resource{
		Images:   coverTestImages(1, 2, 3),
		CoverID:  coverUintPointer(3),
		CoverIDs: []uint{1, 2, 99},
	}
	first := resource.ToView()
	if first.Image == nil || first.Image.ID != 1 {
		t.Fatalf("ToView image = %v, want deterministic first candidate 1", first.Image)
	}
	if got, want := coverTestImageIDs(first.CoverImages), []uint{1, 2}; !slices.Equal(got, want) {
		t.Fatalf("ToView cover candidates = %v, want %v", got, want)
	}
	for i := 0; i < 20; i++ {
		again := resource.ToView()
		if again.Image == nil || again.Image.ID != first.Image.ID {
			t.Fatalf("ToView changed between calls: first=%d again=%v", first.Image.ID, again.Image)
		}
		if got, want := coverTestImageIDs(again.CoverImages), []uint{1, 2}; !slices.Equal(got, want) {
			t.Fatalf("ToView candidates changed between calls: %v", got)
		}
	}

	legacy := Resource{Images: coverTestImages(1, 2, 3), CoverID: coverUintPointer(3)}
	legacyView := legacy.ToView()
	if legacyView.Image == nil || legacyView.Image.ID != 3 || !slices.Equal(coverTestImageIDs(legacyView.CoverImages), []uint{3}) {
		t.Fatalf("legacy ToView got image=%v candidates=%v", legacyView.Image, coverTestImageIDs(legacyView.CoverImages))
	}

	fallback := Resource{Images: coverTestImages(7, 8)}
	fallbackView := fallback.ToView()
	if fallbackView.Image == nil || fallbackView.Image.ID != 7 || !slices.Equal(coverTestImageIDs(fallbackView.CoverImages), []uint{7}) {
		t.Fatalf("fallback ToView got image=%v candidates=%v", fallbackView.Image, coverTestImageIDs(fallbackView.CoverImages))
	}

	empty := Resource{}
	emptyView := empty.ToView()
	if emptyView.Image != nil || len(emptyView.CoverImages) != 0 {
		t.Fatalf("empty ToView got image=%v candidates=%v", emptyView.Image, emptyView.CoverImages)
	}
}

func TestResourceToDetailViewIsDeterministic(t *testing.T) {
	resource := Resource{
		Images:   coverTestImages(1, 2, 3),
		CoverID:  coverUintPointer(3),
		CoverIDs: []uint{1, 3, 99, 1},
	}
	view := resource.ToDetailView()
	if !slices.Equal(view.CoverIDs, []uint{1, 3}) {
		t.Fatalf("ToDetailView CoverIDs = %v, want [1 3]", view.CoverIDs)
	}
	if view.CoverID == nil || *view.CoverID != 3 {
		t.Fatalf("ToDetailView CoverID = %v, want stored legacy cover 3", view.CoverID)
	}
	again := resource.ToDetailView()
	if again.CoverID == nil || *again.CoverID != *view.CoverID {
		t.Fatalf("ToDetailView changed between calls: first=%v again=%v", view.CoverID, again.CoverID)
	}

	legacy := Resource{Images: coverTestImages(1, 2), CoverID: coverUintPointer(2)}
	legacyView := legacy.ToDetailView()
	if legacyView.CoverID == nil || *legacyView.CoverID != 2 || !slices.Equal(legacyView.CoverIDs, []uint{2}) {
		t.Fatalf("legacy ToDetailView got cover=%v candidates=%v", legacyView.CoverID, legacyView.CoverIDs)
	}

	withoutCoverResource := Resource{Images: coverTestImages(1, 2)}
	withoutCover := withoutCoverResource.ToDetailView()
	if withoutCover.CoverID != nil || len(withoutCover.CoverIDs) != 0 {
		t.Fatalf("no-cover ToDetailView got cover=%v candidates=%v", withoutCover.CoverID, withoutCover.CoverIDs)
	}
}
