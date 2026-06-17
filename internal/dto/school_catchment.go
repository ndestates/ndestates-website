package dto

import (
	"github.com/politepixels/politepages-piko/piko_provider/pp"
)

// PrimarySchoolCatchment represents a primary school catchment area in Jersey.
type PrimarySchoolCatchment struct {
	Name pp.Text `json:"name"`

	Slug pp.Slug `json:"slug"`
}

// PrimarySchoolCatchmentSchema defines the schema for the PrimarySchoolCatchment content type.
var PrimarySchoolCatchmentSchema = pp.Schema(func(p *PrimarySchoolCatchment, f pp.Fields[PrimarySchoolCatchment]) {
	f.Field(&p.Name).Required().MaxLength(100).Label("School Name").CreationField()
	f.Field(&p.Slug).Required().MaxLength(100).Label("URL Slug").AutoGenerate(pp.Slugify(&p.Name))

	f.Group("basic", "Basic Information", &p.Name, &p.Slug)
})

// NameString returns the school name as a string.
func (p PrimarySchoolCatchment) NameString() string { return p.Name.String() }

// SlugString returns the slug as a string.
func (p PrimarySchoolCatchment) SlugString() string { return p.Slug.String() }

// SecondarySchoolCatchment represents a secondary school catchment area in Jersey.
type SecondarySchoolCatchment struct {
	Name pp.Text `json:"name"`

	Slug pp.Slug `json:"slug"`
}

// SecondarySchoolCatchmentSchema defines the schema for the SecondarySchoolCatchment content type.
var SecondarySchoolCatchmentSchema = pp.Schema(func(s *SecondarySchoolCatchment, f pp.Fields[SecondarySchoolCatchment]) {
	f.Field(&s.Name).Required().MaxLength(100).Label("School Name").CreationField()
	f.Field(&s.Slug).Required().MaxLength(100).Label("URL Slug").AutoGenerate(pp.Slugify(&s.Name))

	f.Group("basic", "Basic Information", &s.Name, &s.Slug)
})

// NameString returns the school name as a string.
func (s SecondarySchoolCatchment) NameString() string { return s.Name.String() }

// SlugString returns the slug as a string.
func (s SecondarySchoolCatchment) SlugString() string { return s.Slug.String() }

func init() {
	pp.MustRegister[PrimarySchoolCatchment]("primary-school-catchments", PrimarySchoolCatchmentSchema,
		pp.WithDisplayName("Primary School Catchments"),
		pp.WithDescription("Primary school catchment areas in Jersey"),
		pp.WithIcon("school"),
		pp.WithTitleField("name"),
	)

	pp.MustRegister[SecondarySchoolCatchment]("secondary-school-catchments", SecondarySchoolCatchmentSchema,
		pp.WithDisplayName("Secondary School Catchments"),
		pp.WithDescription("Secondary school catchment areas in Jersey"),
		pp.WithIcon("school"),
		pp.WithTitleField("name"),
	)
}
