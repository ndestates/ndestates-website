package dto

import (
	"github.com/politepixels/politepages-piko/piko_provider/pp"
)

// Article represents a news article or blog post.
type Article struct {
	Title     pp.Text            `json:"title"`

	Slug      pp.Text            `json:"slug"`

	Author    pp.Ref[TeamMember] `json:"author"`

	Banner    pp.Image           `json:"banner"`

	Thumbnail pp.Image           `json:"thumbnail"`

	Body      pp.RichText        `json:"body"`
}

// ArticleSchema defines the schema for the Article content type.
var ArticleSchema = pp.Schema(func(a *Article, f pp.Fields[Article]) {
	f.Field(&a.Title).Required().MaxLength(200).Label("Article Title").CreationField()
	f.Field(&a.Slug).Required().MaxLength(100).Label("URL Slug")
	f.Field(&a.Author).Required().Label("Author").AutoEmbed()

	f.Field(&a.Banner).Required().Label("Banner Image").
		ImageVariantWidths(640, 1280, 1920).
		ImageVariantFormats("webp", "avif").
		ImageVariantQuality(80).
		ImageVariantFit("cover")

	f.Field(&a.Thumbnail).Required().Label("Thumbnail Image").
		ImageVariantWidths(300, 600).
		ImageVariantFormats("webp").
		ImageVariantQuality(75).
		ImageVariantFit("cover")

	f.Field(&a.Body).Required().Label("Article Body")

	f.Group("basic", "Basic Information", &a.Title, &a.Slug, &a.Author)
	f.Group("images", "Images", &a.Banner, &a.Thumbnail)
	f.Group("content", "Content", &a.Body)
})

func init() {
	pp.MustRegister[Article]("articles", ArticleSchema,
		pp.WithDisplayName("Articles"),
		pp.WithDescription("News articles and blog posts"),
		pp.WithIcon("newspaper"),
		pp.WithTitleField("title"),
	)
}

// Helper methods for backward compatibility and template usage

// TitleString returns the title as a string.
func (a Article) TitleString() string {
	return a.Title.String()
}

// SlugString returns the slug as a string.
func (a Article) SlugString() string {
	return a.Slug.String()
}

// BannerUrl returns the banner image URL for backward compatibility.
func (a Article) BannerUrl() string {
	return a.Banner.URL
}

// ThumbnailUrl returns the thumbnail image URL for backward compatibility.
func (a Article) ThumbnailUrl() string {
	return a.Thumbnail.URL
}

// BodyStrings returns the body as a slice of strings.
func (a Article) BodyStrings() []string {
	return a.Body.Strings()
}

// BodyFirst returns the first paragraph of the body.
func (a Article) BodyFirst() string {
	return a.Body.First()
}

// GetAuthor returns the author TeamMember if populated.
func (a Article) GetAuthor() TeamMember {
	return a.Author.Get()
}

// HasAuthor returns true if the author is populated.
func (a Article) HasAuthor() bool {
	return a.Author.HasItem()
}

// MatchesSlug returns true if the slug matches the given string.
func (a Article) MatchesSlug(slug string) bool {
	return a.Slug.Equals(slug)
}
