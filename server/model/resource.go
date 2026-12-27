package model

import (
	"strings"
	"time"

	"gorm.io/gorm"
)

type Resource struct {
	gorm.Model
	Title             string
	AlternativeTitles []string `gorm:"serializer:json"`
	Links             []Link   `gorm:"serializer:json"`
	ReleaseDate       *time.Time
	Article           string
	Images            []Image `gorm:"many2many:resource_images;"`
	CoverID           *uint
	CoverIDs          []uint `gorm:"serializer:json"`
	Tags              []Tag  `gorm:"many2many:resource_tags;"`
	Files             []File `gorm:"foreignKey:ResourceID"`
	UserID            uint
	User              User
	Views             uint
	Downloads         uint
	Comments          uint
	ModifiedTime      time.Time
	Gallery           []uint      `gorm:"serializer:json"`
	GalleryNsfw       []uint      `gorm:"serializer:json"`
	Characters        []Character `gorm:"foreignKey:ResourceID"`
}

type Link struct {
	URL   string `json:"url"`
	Label string `json:"label"`
}

type ResourceView struct {
	ID          uint        `json:"id"`
	Title       string      `json:"title"`
	Subtitle    string      `json:"subtitle,omitempty"`
	CreatedAt   time.Time   `json:"created_at"`
	ReleaseDate *time.Time  `json:"release_date,omitempty"`
	Tags        []TagView   `json:"tags"`
	Image       *ImageView  `json:"image"`
	CoverImages []ImageView `json:"coverImages"`
	Author      UserView    `json:"author"`
}

type ResourceStatsView struct {
	ID        uint   `json:"id"`
	Title     string `json:"title"`
	Views     uint   `json:"views"`
	Downloads uint   `json:"downloads"`
	FileCount int    `json:"file_count"`
}

type ResourceDetailView struct {
	ID                uint            `json:"id"`
	Title             string          `json:"title"`
	AlternativeTitles []string        `json:"alternativeTitles"`
	Links             []Link          `json:"links"`
	Article           string          `json:"article"`
	CreatedAt         time.Time       `json:"createdAt"`
	ReleaseDate       *time.Time      `json:"releaseDate,omitempty"`
	Tags              []TagView       `json:"tags"`
	Images            []ImageView     `json:"images"`
	CoverID           *uint           `json:"coverId,omitempty"`
	CoverIDs          []uint          `json:"coverIds"`
	Files             []FileView      `json:"files"`
	Author            UserView        `json:"author"`
	Views             uint            `json:"views"`
	Downloads         uint            `json:"downloads"`
	Comments          uint            `json:"comments"`
	Related           []ResourceView  `json:"related"`
	Relations         []RelationView  `json:"relations"`
	Gallery           []uint          `json:"gallery"`
	GalleryNsfw       []uint          `json:"galleryNsfw"`
	Characters        []CharacterView `json:"characters"`
	Ratings           map[string]int  `json:"ratings"`
}

type LowResResourceImageView struct {
	ResourceID  uint   `json:"resource_id"`
	Title       string `json:"title"`
	ImageID     uint   `json:"image_id"`
	ImageWidth  int    `json:"image_width"`
	ImageHeight int    `json:"image_height"`
}

// ValidCoverCandidateIDs returns the explicitly selected cover candidates that
// still belong to the resource. Legacy resources with only CoverID set are
// treated as a single candidate. An empty result means "use the first image".
func (r *Resource) ValidCoverCandidateIDs() []uint {
	imageIDs := make(map[uint]struct{}, len(r.Images))
	for _, img := range r.Images {
		imageIDs[img.ID] = struct{}{}
	}
	if len(r.CoverIDs) > 0 {
		seen := make(map[uint]struct{}, len(r.CoverIDs))
		out := make([]uint, 0, len(r.CoverIDs))
		for _, id := range r.CoverIDs {
			if _, ok := imageIDs[id]; !ok {
				continue
			}
			if _, dup := seen[id]; dup {
				continue
			}
			seen[id] = struct{}{}
			out = append(out, id)
		}
		if len(out) > 0 {
			return out
		}
	}
	if r.CoverID != nil {
		if _, ok := imageIDs[*r.CoverID]; ok {
			return []uint{*r.CoverID}
		}
	}
	return []uint{}
}

// coverImages returns every valid cover candidate for frontend-side random
// selection. Legacy single covers are a single candidate, and resources with
// no explicit cover fall back to their first attached image.
func (r *Resource) coverImages() []ImageView {
	candidateIDs := r.ValidCoverCandidateIDs()
	if len(candidateIDs) == 0 {
		if len(r.Images) == 0 {
			return []ImageView{}
		}
		return []ImageView{r.Images[0].ToView()}
	}
	imagesByID := make(map[uint]Image, len(r.Images))
	for _, img := range r.Images {
		imagesByID[img.ID] = img
	}
	out := make([]ImageView, 0, len(candidateIDs))
	for _, id := range candidateIDs {
		if img, ok := imagesByID[id]; ok {
			out = append(out, img.ToView())
		}
	}
	return out
}

func (r *Resource) ToView() ResourceView {
	tags := make([]TagView, len(r.Tags))
	for i, tag := range r.Tags {
		tags[i] = *tag.ToView()
	}

	covers := r.coverImages()
	var image *ImageView
	if len(covers) > 0 {
		v := covers[0]
		image = &v
	}

	return ResourceView{
		ID:          r.ID,
		Title:       r.Title,
		Subtitle:    firstNonEmpty(r.AlternativeTitles),
		CreatedAt:   r.CreatedAt,
		ReleaseDate: r.ReleaseDate,
		Tags:        tags,
		Image:       image,
		CoverImages: covers,
		Author:      r.User.ToView(),
	}
}

func firstNonEmpty(ss []string) string {
	for _, s := range ss {
		if t := strings.TrimSpace(s); t != "" {
			return t
		}
	}
	return ""
}

func (r *Resource) ToDetailView() ResourceDetailView {
	images := make([]ImageView, len(r.Images))
	for i, image := range r.Images {
		images[i] = image.ToView()
	}
	tags := make([]TagView, len(r.Tags))
	for i, tag := range r.Tags {
		tags[i] = *tag.ToView()
	}

	files := make([]FileView, len(r.Files))
	for i, file := range r.Files {
		files[i] = *file.ToView()
	}
	characters := make([]CharacterView, len(r.Characters))
	for i, character := range r.Characters {
		characters[i] = *character.ToView()
	}
	return ResourceDetailView{
		ID:                r.ID,
		Title:             r.Title,
		AlternativeTitles: r.AlternativeTitles,
		Links:             r.Links,
		Article:           r.Article,
		CreatedAt:         r.CreatedAt,
		ReleaseDate:       r.ReleaseDate,
		Tags:              tags,
		Images:            images,
		CoverID:           r.CoverID,
		CoverIDs:          r.ValidCoverCandidateIDs(),
		Files:             files,
		Author:            r.User.ToView(),
		Views:             r.Views,
		Downloads:         r.Downloads,
		Comments:          r.Comments,
		Gallery:           r.Gallery,
		GalleryNsfw:       r.GalleryNsfw,
		Characters:        characters,
	}
}
