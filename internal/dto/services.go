package dto

import (
	"github.com/politepixels/politepages-piko/piko_provider/pp"
)

// Service represents a service offered by the estate agency.
type Service struct {
	Title pp.Text `json:"title"`

	Slug pp.Text `json:"slug"`

	Summary pp.Text `json:"summary"`

	BannerImage pp.Image `json:"banner_image"`

	FullDescription pp.RichText `json:"full_description"`
}

// ServiceSchema defines the schema for the Service content type.
var ServiceSchema = pp.Schema(func(s *Service, f pp.Fields[Service]) {
	f.Field(&s.Title).Required().MaxLength(200).Label("Service Title").CreationField()
	f.Field(&s.Slug).Required().MaxLength(100).Label("URL Slug")
	f.Field(&s.Summary).Required().MaxLength(500).Label("Summary")

	f.Field(&s.BannerImage).Required().Label("Banner Image").
		ImageVariantWidths(640, 1280).
		ImageVariantFormats("webp").
		ImageVariantQuality(80).
		ImageVariantFit("cover")

	f.Field(&s.FullDescription).Required().Label("Full Description")

	f.Group("basic", "Basic Information", &s.Title, &s.Slug, &s.Summary)
	f.Group("content", "Content", &s.BannerImage, &s.FullDescription)
})

func init() {
	pp.MustRegister[Service]("services", ServiceSchema,
		pp.WithDisplayName("Services"),
		pp.WithDescription("Services offered by the estate agency"),
		pp.WithIcon("briefcase"),
		pp.WithTitleField("title"),
	)
}

// BannerUrl returns the banner image URL for backward compatibility.
func (s Service) BannerUrl() string {
	return s.BannerImage.URL
}

// TitleString returns the title as a string.
func (s Service) TitleString() string {
	return s.Title.String()
}

// SlugString returns the slug as a string.
func (s Service) SlugString() string {
	return s.Slug.String()
}

// SummaryString returns the summary as a string.
func (s Service) SummaryString() string {
	return s.Summary.String()
}

// FullDescriptionStrings returns the full description as a slice of strings.
func (s Service) FullDescriptionStrings() []string {
	return s.FullDescription.Strings()
}

// MatchesSlug returns true if the slug matches the given string.
func (s Service) MatchesSlug(slug string) bool {
	return s.Slug.Equals(slug)
}
