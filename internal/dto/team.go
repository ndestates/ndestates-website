package dto

import (
	"github.com/politepixels/politepages-piko/piko_provider/pp"
)

// TeamMember represents a staff member of the estate agency.
type TeamMember struct {
	FirstName   pp.Text     `json:"first_name"`

	LastName    pp.Text     `json:"last_name"`

	Slug        pp.Text     `json:"slug"`

	JobTitle    pp.Text     `json:"job_title"`

	Image       pp.Image    `json:"image"`

	Email       pp.Email    `json:"email"`

	PhoneNumber pp.Text     `json:"phone_number"`

	Bio         pp.RichText `json:"bio"`

	Expandable  pp.Boolean  `json:"expandable"`
}

// TeamMemberSchema defines the schema for the TeamMember content type.
var TeamMemberSchema = pp.Schema(func(t *TeamMember, f pp.Fields[TeamMember]) {
	f.Field(&t.FirstName).Required().MaxLength(100).Label("First Name").CreationField()
	f.Field(&t.LastName).Required().MaxLength(100).Label("Last Name").CreationField()
	f.Field(&t.Slug).Required().MaxLength(100).Label("URL Slug")
	f.Field(&t.JobTitle).Required().MaxLength(200).Label("Job Title")

	f.Field(&t.Image).Label("Profile Photo").
		ImageVariantWidths(100, 200, 400).
		ImageVariantFormats("webp").
		ImageVariantQuality(75).
		ImageVariantFit("cover")

	f.Field(&t.Email).Required().Label("Email Address")
	f.Field(&t.PhoneNumber).Label("Phone Number")
	f.Field(&t.Bio).Label("Biography")
	f.Field(&t.Expandable).Label("Show Expanded Profile")

	f.Group("basic", "Basic Information", &t.FirstName, &t.LastName, &t.Slug, &t.JobTitle)
	f.Group("contact", "Contact Details", &t.Email, &t.PhoneNumber)
	f.Group("profile", "Profile", &t.Image, &t.Bio, &t.Expandable)
})

func init() {
	pp.MustRegister[TeamMember]("team-members", TeamMemberSchema,
		pp.WithDisplayName("Team Members"),
		pp.WithDescription("Staff members of the estate agency"),
		pp.WithIcon("users"),
		pp.WithTitleField("first_name"),
	)
}

// Helper methods for backward compatibility and template usage

// FullName returns the full name of the team member.
func (t TeamMember) FullName() string {
	return string(t.FirstName) + " " + string(t.LastName)
}

// ImageUrl returns the image URL for backward compatibility.
// Returns the default avatar if no profile picture is set.
func (t TeamMember) ImageUrl() string {
	if t.Image.URL == "" {
		return "@/lib/img/default-avatar.jpg"
	}
	return t.Image.URL
}

// SlugString returns the slug as a string.
func (t TeamMember) SlugString() string {
	return t.Slug.String()
}

// FirstNameString returns the first name as a string.
func (t TeamMember) FirstNameString() string {
	return t.FirstName.String()
}

// LastNameString returns the last name as a string.
func (t TeamMember) LastNameString() string {
	return t.LastName.String()
}

// JobTitleString returns the job title as a string.
func (t TeamMember) JobTitleString() string {
	return t.JobTitle.String()
}

// EmailString returns the email as a string.
func (t TeamMember) EmailString() string {
	return t.Email.String()
}

// PhoneNumberString returns the phone number as a string.
func (t TeamMember) PhoneNumberString() string {
	return t.PhoneNumber.String()
}

// BioStrings returns the bio as a slice of strings.
func (t TeamMember) BioStrings() []string {
	return t.Bio.Strings()
}

// MatchesSlug returns true if the slug matches the given string.
func (t TeamMember) MatchesSlug(slug string) bool {
	return t.Slug.Equals(slug)
}
