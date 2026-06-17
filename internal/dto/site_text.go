package dto

import "github.com/politepixels/politepages-piko/piko_provider/pp"

// SiteText holds miscellaneous text content managed via the CMS.
// Registered as a singleton blueprint — only one page exists.
type SiteText struct {
	// Homepage
	HomepageIntroHeading pp.Text     `json:"homepage_intro_heading"`

	HomepageIntroBody    pp.RichText `json:"homepage_intro_body"`

	// About us page
	AboutUsBody      pp.RichText `json:"about_us_body"`

	AboutUsTeamIntro pp.RichText `json:"about_us_team_intro"`

	// Property page disclaimers
	AntiMoneyLaundering         pp.RichText `json:"anti_money_laundering"`

	JerseyHousingQualifications pp.RichText `json:"jersey_housing_qualifications"`

	Disclaimer                  pp.RichText `json:"disclaimer"`

	// Homepage featured properties (ordered by CMS user)
	FeaturedForSale []pp.Ref[PropertyData] `json:"featured_for_sale"`

	FeaturedForRent []pp.Ref[PropertyData] `json:"featured_for_rent"`
}

// SiteTextSchema defines the schema for the SiteText content type.
var SiteTextSchema = pp.Schema(func(s *SiteText, f pp.Fields[SiteText]) {
	f.Field(&s.HomepageIntroHeading).Required().MaxLength(300).Label("Homepage Intro Heading")
	f.Field(&s.HomepageIntroBody).Required().Label("Homepage Intro Body")
	f.Field(&s.AboutUsBody).Required().Label("About Us Body")
	f.Field(&s.AboutUsTeamIntro).Required().Label("About Us Team Intro")
	f.Field(&s.AntiMoneyLaundering).Required().Label("Anti-Money Laundering")
	f.Field(&s.JerseyHousingQualifications).Required().Label("Jersey Housing Qualifications")
	f.Field(&s.Disclaimer).Required().Label("Disclaimer")

	f.Group("homepage", "Homepage", &s.HomepageIntroHeading, &s.HomepageIntroBody)
	f.Group("about_us", "About Us", &s.AboutUsBody, &s.AboutUsTeamIntro)
	f.Field(&s.FeaturedForSale).AutoEmbed().MaxItems(6).Label("Featured Properties For Sale").Filter("listing_type", "eq", "sale")
	f.Field(&s.FeaturedForRent).AutoEmbed().MaxItems(6).Label("Featured Properties For Rent").Filter("listing_type", "eq", "rent")

	f.Group("disclaimers", "Property Disclaimers", &s.AntiMoneyLaundering, &s.JerseyHousingQualifications, &s.Disclaimer)
	f.Group("featured", "Featured Properties", &s.FeaturedForSale, &s.FeaturedForRent)
})

func init() {
	pp.MustRegister[SiteText]("site-text", SiteTextSchema,
		pp.WithSingleton(),
		pp.WithDisplayName("Site Text"),
		pp.WithDescription("Miscellaneous text content used across the site"),
		pp.WithIcon("file-text"),
	)
}
