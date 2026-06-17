package dto

import (
	"time"

	"github.com/politepixels/politepages-piko/piko_provider/pp"
)

// Parish represents the Jersey parish where a property is located.
type Parish int

const (
	ParishStHelier Parish = iota

	ParishStBrelade

	ParishStSaviour

	ParishGrouville

	ParishStClement

	ParishStMary

	ParishStPeter

	ParishStJohn

	ParishStOuen

	ParishTrinity

	ParishStLawrence

	ParishStMartin
)

// PropertyStatus represents the current status of a property listing.
type PropertyStatus int

const (
	PropertyStatusAvailable PropertyStatus = iota

	PropertyStatusSoldByNDE

	PropertyStatusSold

	PropertyStatusUnderOfferWithNDE

	PropertyStatusUnderOffer
)

// ListingType represents whether a property is for rent or sale.
type ListingType int

const (
	ListingTypeRent ListingType = iota

	ListingTypeSale
)

// Qualifications represents the qualification requirements for a property.
type Qualifications int

const (
	QualificationsNoQual Qualifications = iota

	QualificationsQualOnly
)

// Tenure represents the tenure type of a property.
type Tenure int

const (
	TenureNotApplicable Tenure = iota

	TenureFreehold

	TenureShareTransfer

	TenureFlyingFreehold
)

// PetPolicy represents the pet policy for a property.
type PetPolicy int

const (
	PetPolicyAllowed PetPolicy = iota

	PetPolicyNotAllowed

	PetPolicyNotApplicable

	PetPolicyNegotiable
)

// LeaseTerm represents the lease duration for a rental property.
type LeaseTerm int

const (
	LeaseTermNotApplicable LeaseTerm = iota

	LeaseTerm6Months

	LeaseTerm9Months

	LeaseTerm1Year

	LeaseTerm2Years

	LeaseTerm3Years
)

// PropertyType represents the type of property (e.g. House, Apartment).
type PropertyType int

const (
	PropertyTypeHouse PropertyType = iota

	PropertyTypeApartment

	PropertyTypeDuplex

	PropertyTypeStudio

	PropertyTypeParkingSpace
)

// PropertyStyle represents the architectural style of a property.
type PropertyStyle int

const (
	PropertyStyleDetached PropertyStyle = iota

	PropertyStyleSemiDetached

	PropertyStyleTerraced

	PropertyStyleGarageLinked

	PropertyStyleEndTerraced

	PropertyStyleBungalow

	PropertyStyleFlattedDwelling

	PropertyStyleLoftStyle

	PropertyStyleSecureUnderCoverParking

	PropertyStyleOpenParking
)

// PriceType represents how the property price should be interpreted.
type PriceType int

const (
	PriceTypeAsking PriceType = iota

	PriceTypeOffersOver

	PriceTypeFixed

	PriceTypePOA

	PriceTypeSaleByTender

	PriceTypeGuidePrice

	PriceTypeAndiumSchemeAskingPrice
)

// RoomSetup represents the room configuration of a property.
type RoomSetup struct {
	Bedrooms           pp.Number  `json:"bedrooms"`

	Bathrooms          pp.Number  `json:"bathrooms"`

	Parking            pp.Number  `json:"parking"`

	ParkingApproximate pp.Boolean `json:"parking_approximate"`

	Receptions         pp.Number  `json:"receptions"`
}

// RoomSetupSchema defines the schema for the RoomSetup content type.
var RoomSetupSchema = pp.Schema(func(r *RoomSetup, f pp.Fields[RoomSetup]) {
	f.Field(&r.Bedrooms).Required().Min(0).Label("Bedrooms")
	f.Field(&r.Bathrooms).Required().Min(0).Label("Bathrooms")
	f.Field(&r.Parking).Required().Min(0).Label("Parking Spaces")
	f.Field(&r.ParkingApproximate).Label("Parking Spaces Are Approximate")
	f.Field(&r.Receptions).Required().Min(0).Label("Reception Rooms")
})

// OpenViewingData represents open viewing information for a property.
type OpenViewingData struct {
	Enabled      pp.Boolean         `json:"enabled"`

	Date         pp.Date            `json:"date"`

	Time         pp.Text            `json:"time"`

	ViewingAgent pp.Ref[TeamMember] `json:"viewing_agent"`
}

// OpenViewingDataSchema defines the schema for the OpenViewingData content type.
var OpenViewingDataSchema = pp.Schema(func(o *OpenViewingData, f pp.Fields[OpenViewingData]) {
	f.Field(&o.Enabled).Label("Enable Open Viewing")
	f.Field(&o.Date).Label("Viewing Date")
	f.Field(&o.Time).Label("Viewing Time")
	f.Field(&o.ViewingAgent).Label("Viewing Agent").AutoEmbed()
})

// PlanningPermission represents planning permission information for a property.
type PlanningPermission struct {
	Description pp.Text `json:"description"`

	URL         pp.URL  `json:"url"`
}

// PlanningPermissionSchema defines the schema for the PlanningPermission content type.
var PlanningPermissionSchema = pp.Schema(func(p *PlanningPermission, f pp.Fields[PlanningPermission]) {
	f.Field(&p.Description).Label("Description")
	f.Field(&p.URL).Label("Planning URL")
})

// PropertyData represents a real estate property listing.
type PropertyData struct {
	Title                    pp.Text                          `json:"title"`

	Slug                     pp.Slug                          `json:"slug"`

	Parish                   pp.Enum[Parish]                  `json:"parish"`

	PropertyStatus           pp.Enum[PropertyStatus]          `json:"property_status"`

	ListingType              pp.Enum[ListingType]             `json:"listing_type"`

	PropertyType             pp.Enum[PropertyType]            `json:"property_type"`

	PropertyStyle            pp.Enum[PropertyStyle]           `json:"property_style"`

	PropertyPrice            pp.Number                        `json:"property_price"`

	PriceType                pp.Enum[PriceType]               `json:"price_type"`

	Images                   []pp.Image                       `json:"images"`

	Qualifications           pp.Enum[Qualifications]          `json:"qualifications"`

	Tenure                   pp.Enum[Tenure]                  `json:"tenure"`

	HouseName                pp.Text                          `json:"house_name"`

	Address                  pp.Text                          `json:"address"`

	ServiceCharge            pp.Number                        `json:"service_charge"`

	ParishRates              pp.Number                        `json:"parish_rates"`

	Deposit                  pp.Number                        `json:"deposit"`

	LeaseTerm                pp.Enum[LeaseTerm]               `json:"lease_term"`

	PropertyRefNo            pp.Text                          `json:"property_ref_no"`

	PropertyOverview         pp.RichText                      `json:"property_overview"`

	Accommodation            pp.RichText                      `json:"accommodation"`

	RoomSetup                pp.Embedded[RoomSetup]           `json:"room_setup"`

	OpenViewing              pp.Embedded[OpenViewingData]     `json:"open_viewing"`

	ChainFree                pp.Boolean                       `json:"chain_free"`

	PetPolicy                pp.Enum[PetPolicy]               `json:"pet_policy"`

	PlanningPermission       pp.Embedded[PlanningPermission]  `json:"planning_permission"`

	PrimarySchoolCatchment   pp.Ref[PrimarySchoolCatchment]   `json:"primary_school_catchment"`

	SecondarySchoolCatchment pp.Ref[SecondarySchoolCatchment] `json:"secondary_school_catchment"`

	FloorPlan                *pp.Image                        `json:"floor_plan"`

	Brochures                []pp.Document                    `json:"brochures"`

	VirtualTourURL           pp.URL                           `json:"virtual_tour_url"`

	Latitude                 pp.Text                          `json:"latitude"`

	Longitude                pp.Text                          `json:"longitude"`

	MapLocationURL           pp.URL                           `json:"map_location_url"`

	WhatThreeWords           pp.Text                          `json:"what_three_words"`

	ListingAgent             pp.Ref[TeamMember]               `json:"listing_agent"`

	HideFromFeed             pp.Boolean                       `json:"hide_from_feed"`

	ShowInListings           pp.Boolean                       `json:"show_in_listings"`
}

// PropertyDataSchema defines the schema for the PropertyData content type.
var PropertyDataSchema = pp.Schema(func(p *PropertyData, f pp.Fields[PropertyData]) {
	// Basic Information
	f.Field(&p.Title).Required().MaxLength(200).Label("Property Title").CreationField()
	f.Field(&p.Slug).Required().MaxLength(100).Label("URL Slug").AutoGenerate(pp.Slugify(&p.Title))
	f.Field(&p.PropertyRefNo).Required().MaxLength(50).Label("Property Reference").Searchable().Sortable().ColumnVisible()
	f.Field(&p.HouseName).MaxLength(200).Label("House Name").Searchable().ColumnVisible()
	f.Field(&p.Address).Required().MaxLength(500).Label("Address").Searchable()

	// Classification
	f.Field(&p.Parish).Required().Label("Parish").Options(
		ParishStHelier,
		ParishStBrelade,
		ParishStSaviour,
		ParishGrouville,
		ParishStClement,
		ParishStMary,
		ParishStPeter,
		ParishStJohn,
		ParishStOuen,
		ParishTrinity,
		ParishStLawrence,
		ParishStMartin,
	)
	f.Field(&p.PropertyStatus).Required().Label("Property Status").ColumnVisible().Options(
		PropertyStatusAvailable,
		PropertyStatusSoldByNDE,
		PropertyStatusSold,
		PropertyStatusUnderOfferWithNDE,
		PropertyStatusUnderOffer,
	)
	f.Field(&p.ListingType).Required().Label("Listing Type").ColumnVisible().Options(
		ListingTypeRent,
		ListingTypeSale,
	)
	f.Field(&p.PropertyType).Required().Label("Property Type").Options(
		PropertyTypeHouse,
		PropertyTypeApartment,
		PropertyTypeDuplex,
		PropertyTypeStudio,
		PropertyTypeParkingSpace,
	)
	f.Field(&p.PropertyStyle).Label("Property Style").Options(
		PropertyStyleDetached,
		PropertyStyleSemiDetached,
		PropertyStyleTerraced,
		PropertyStyleGarageLinked,
		PropertyStyleEndTerraced,
		PropertyStyleBungalow,
		PropertyStyleFlattedDwelling,
		PropertyStyleLoftStyle,
		PropertyStyleSecureUnderCoverParking,
		PropertyStyleOpenParking,
	)
	f.Field(&p.Qualifications).Required().Label("Qualification Requirements").Options(
		QualificationsNoQual,
		QualificationsQualOnly,
	)
	f.Field(&p.Tenure).Required().Label("Tenure Type").Options(
		TenureNotApplicable,
		TenureFreehold,
		TenureShareTransfer,
		TenureFlyingFreehold,
	)

	// Pricing
	f.Field(&p.PropertyPrice).Required().Min(0).Label("Property Price")
	f.Field(&p.PriceType).Required().Label("Price Type").Options(
		PriceTypeAsking,
		PriceTypeOffersOver,
		PriceTypeFixed,
		PriceTypePOA,
		PriceTypeSaleByTender,
		PriceTypeGuidePrice,
		PriceTypeAndiumSchemeAskingPrice,
	)
	f.Field(&p.ServiceCharge).Min(0).Label("Service Charge")
	f.Field(&p.ParishRates).Min(0).Label("Parish Rates")
	f.Field(&p.Deposit).Min(0).Label("Deposit")
	f.Field(&p.LeaseTerm).Label("Lease Term").Options(
		LeaseTermNotApplicable,
		LeaseTerm6Months,
		LeaseTerm9Months,
		LeaseTerm1Year,
		LeaseTerm2Years,
		LeaseTerm3Years,
	)

	// Room Configuration
	f.Field(&p.RoomSetup).Label("Room Setup")

	// Content
	f.Field(&p.PropertyOverview).Required().Label("Property Overview")
	f.Field(&p.Accommodation).Label("Accommodation Details")

	// Media
	f.Field(&p.Images).Required().MinItems(1).MaxItems(75).Label("Property Images").
		ImageVariantWidths(
			400,  // Mobile thumbnails, small cards (serves 200@2x)
			800,  // Desktop thumbnails, medium cards (serves 400@2x)
			1200, // Hero images, medium screens (serves 600@2x)
			1920, // Full-width, large screens (serves 960@2x)
		).
		ImageVariantFormats("webp").
		ImageVariantQuality(80).
		ImageVariantFit("cover")

	f.Field(&p.FloorPlan).Label("Floor Plan").
		ImageVariantWidths(800, 1600).
		ImageVariantFormats("webp", "jpeg").
		ImageVariantQuality(85).
		ImageVariantFit("contain")

	f.Field(&p.Brochures).MaxItems(10).Label("Brochures")

	f.Field(&p.VirtualTourURL).Label("Virtual Tour URL")
	f.Field(&p.Latitude).Label("Latitude")
	f.Field(&p.Longitude).Label("Longitude")
	f.Field(&p.MapLocationURL).Label("Map Location URL").
		AutoGenerate(pp.Sprintf("https://www.google.com/maps/@%s,%s,17z", &p.Latitude, &p.Longitude))
	f.Field(&p.WhatThreeWords).Optional().Label("What3Words")
	f.Field(&p.ListingAgent).Label("Listing Agent").AutoEmbed()
	f.Field(&p.HideFromFeed).Label("Hide from Feed")
	f.Field(&p.ShowInListings).Label("Show in Listings")

	// Viewing Information
	f.Field(&p.OpenViewing).Label("Open Viewing")

	// Additional Details
	f.Field(&p.ChainFree).Label("Chain Free")
	f.Field(&p.PetPolicy).Label("Pet Policy").Options(
		PetPolicyAllowed,
		PetPolicyNotAllowed,
		PetPolicyNotApplicable,
		PetPolicyNegotiable,
	)
	f.Field(&p.PlanningPermission).Label("Planning Permission")
	f.Field(&p.PrimarySchoolCatchment).Label("Primary School Catchment").AutoEmbed()
	f.Field(&p.SecondarySchoolCatchment).Label("Secondary School Catchment").AutoEmbed()

	// Groups for GUI organisation
	f.Group("basic", "Basic Information", &p.Title, &p.Slug, &p.PropertyRefNo, &p.HouseName, &p.Address, &p.ListingAgent)
	f.Group("classification", "Classification", &p.Parish, &p.PropertyStatus, &p.ListingType, &p.PropertyType, &p.PropertyStyle, &p.Qualifications, &p.Tenure)
	f.Group("pricing", "Pricing", &p.PropertyPrice, &p.PriceType, &p.ServiceCharge, &p.ParishRates, &p.Deposit, &p.LeaseTerm)
	f.Group("rooms", "Rooms", &p.RoomSetup)
	f.Group("content", "Content", &p.PropertyOverview, &p.Accommodation)
	f.Group("media", "Media", &p.Images, &p.FloorPlan, &p.Brochures, &p.VirtualTourURL)
	f.Group("viewing", "Viewing", &p.OpenViewing)
	f.Group("location", "Location", &p.Latitude, &p.Longitude, &p.MapLocationURL, &p.WhatThreeWords)
	f.Group("details", "Additional Details", &p.ChainFree, &p.PetPolicy, &p.PlanningPermission, &p.PrimarySchoolCatchment, &p.SecondarySchoolCatchment, &p.HideFromFeed, &p.ShowInListings)

	// Tabs for page editor organisation
	f.Tab("general", "General", &p.Title, &p.Slug, &p.PropertyRefNo, &p.HouseName, &p.Address, &p.ListingAgent, &p.Parish, &p.PropertyStatus, &p.ListingType, &p.PropertyType, &p.PropertyStyle, &p.Qualifications, &p.PropertyPrice, &p.PriceType)
	f.Tab("sale", "Sale", &p.Tenure, &p.ChainFree, &p.ServiceCharge, &p.ParishRates)
	f.Tab("rental", "Rental", &p.PetPolicy, &p.LeaseTerm, &p.Deposit)
	f.Tab("content", "Content", &p.PropertyOverview, &p.Accommodation, &p.RoomSetup)
	f.Tab("media", "Media", &p.Images, &p.FloorPlan, &p.Brochures, &p.VirtualTourURL)
	f.Tab("location", "Location", &p.Latitude, &p.Longitude, &p.MapLocationURL, &p.WhatThreeWords)
	f.Tab("details", "Details", &p.OpenViewing, &p.PlanningPermission, &p.PrimarySchoolCatchment, &p.SecondarySchoolCatchment, &p.HideFromFeed, &p.ShowInListings)
})

func init() {

	registerPropertyEnumValues()

	pp.MustRegisterEmbedded[RoomSetup]("room-setup", RoomSetupSchema,
		pp.WithDisplayName("Room Setup"),
	)
	pp.MustRegisterEmbedded[OpenViewingData]("open-viewing", OpenViewingDataSchema,
		pp.WithDisplayName("Open Viewing"),
	)
	pp.MustRegisterEmbedded[PlanningPermission]("planning-permission", PlanningPermissionSchema,
		pp.WithDisplayName("Planning Permission"),
	)

	pp.MustRegister[PropertyData]("properties", PropertyDataSchema,
		pp.WithDisplayName("Properties"),
		pp.WithDescription("Real estate property listings"),
		pp.WithIcon("home"),
		pp.WithTitleField("title"),
		pp.WithPageRoutingConfig("slug", "/properties"),
		pp.WithCapability(pp.CapabilitySEO),
	)
}

// registerPropertyEnumValues registers all property-related enum values
// with the pp package so they can be unmarshalled from string format.
func registerPropertyEnumValues() {

	for str, val := range parishFromString {
		pp.RegisterEnumValue(str, int(val))
	}

	for str, val := range propertyStatusFromString {
		pp.RegisterEnumValue(str, int(val))
	}

	for str, val := range listingTypeFromString {
		pp.RegisterEnumValue(str, int(val))
	}

	for str, val := range qualificationsFromString {
		pp.RegisterEnumValue(str, int(val))
	}

	for str, val := range tenureFromString {
		pp.RegisterEnumValue(str, int(val))
	}

	for str, val := range propertyTypeFromString {
		pp.RegisterEnumValue(str, int(val))
	}

	for str, val := range petPolicyFromString {
		pp.RegisterEnumValue(str, int(val))
	}

	for str, val := range leaseTermFromString {
		pp.RegisterEnumValue(str, int(val))
	}

	for str, val := range priceTypeFromString {
		pp.RegisterEnumValue(str, int(val))
	}

	for str, val := range propertyStyleFromString {
		pp.RegisterEnumValue(str, int(val))
	}
}

// Parish string mappings for backward compatibility
var parishStrings = map[Parish]string{
	ParishStHelier:   "st-helier",
	ParishStBrelade:  "st-brelade",
	ParishStSaviour:  "st-saviour",
	ParishGrouville:  "grouville",
	ParishStClement:  "st-clement",
	ParishStMary:     "st-mary",
	ParishStPeter:    "st-peter",
	ParishStJohn:     "st-john",
	ParishStOuen:     "st-ouen",
	ParishTrinity:    "trinity",
	ParishStLawrence: "st-lawrence",
	ParishStMartin:   "st-martin",
}

var parishFromString = map[string]Parish{
	"st-helier":   ParishStHelier,
	"st-brelade":  ParishStBrelade,
	"st-saviour":  ParishStSaviour,
	"grouville":   ParishGrouville,
	"st-clement":  ParishStClement,
	"st-mary":     ParishStMary,
	"st-peter":    ParishStPeter,
	"st-john":     ParishStJohn,
	"st-ouen":     ParishStOuen,
	"trinity":     ParishTrinity,
	"st-lawrence": ParishStLawrence,
	"st-martin":   ParishStMartin,
}

// String returns the string representation of a Parish.
func (p Parish) String() string {
	if s, ok := parishStrings[p]; ok {
		return s
	}
	return ""
}

// ParseParish parses a string to a Parish value.
func ParseParish(s string) Parish {
	if p, ok := parishFromString[s]; ok {
		return p
	}
	return ParishStHelier
}

// PropertyStatus string mappings
var propertyStatusStrings = map[PropertyStatus]string{
	PropertyStatusAvailable:         "available",
	PropertyStatusSoldByNDE:         "sold-by-nde",
	PropertyStatusSold:              "sold",
	PropertyStatusUnderOfferWithNDE: "under-offer-with-nde",
	PropertyStatusUnderOffer:        "under-offer",
}

var propertyStatusFromString = map[string]PropertyStatus{
	"available":            PropertyStatusAvailable,
	"sold-by-nde":          PropertyStatusSoldByNDE,
	"sold":                 PropertyStatusSold,
	"under-offer-with-nde": PropertyStatusUnderOfferWithNDE,
	"under-offer":          PropertyStatusUnderOffer,
}

// String returns the string representation of a PropertyStatus.
func (ps PropertyStatus) String() string {
	if s, ok := propertyStatusStrings[ps]; ok {
		return s
	}
	return ""
}

// ParsePropertyStatus parses a string to a PropertyStatus value.
func ParsePropertyStatus(s string) PropertyStatus {
	if ps, ok := propertyStatusFromString[s]; ok {
		return ps
	}
	return PropertyStatusAvailable
}

// ListingType string mappings
var listingTypeStrings = map[ListingType]string{
	ListingTypeRent: "rent",
	ListingTypeSale: "sale",
}

var listingTypeFromString = map[string]ListingType{
	"rent": ListingTypeRent,
	"sale": ListingTypeSale,
}

// String returns the string representation of a ListingType.
func (lt ListingType) String() string {
	if s, ok := listingTypeStrings[lt]; ok {
		return s
	}
	return ""
}

// ParseListingType parses a string to a ListingType value.
func ParseListingType(s string) ListingType {
	if lt, ok := listingTypeFromString[s]; ok {
		return lt
	}
	return ListingTypeRent
}

// Qualifications string mappings
var qualificationsStrings = map[Qualifications]string{
	QualificationsNoQual:   "no-qual",
	QualificationsQualOnly: "qual-only",
}

var qualificationsFromString = map[string]Qualifications{
	"no-qual":   QualificationsNoQual,
	"qual-only": QualificationsQualOnly,
}

// String returns the string representation of Qualifications.
func (q Qualifications) String() string {
	if s, ok := qualificationsStrings[q]; ok {
		return s
	}
	return ""
}

// ParseQualifications parses a string to a Qualifications value.
func ParseQualifications(s string) Qualifications {
	if q, ok := qualificationsFromString[s]; ok {
		return q
	}
	return QualificationsNoQual
}

// Tenure string mappings
var tenureStrings = map[Tenure]string{
	TenureNotApplicable:  "not-applicable",
	TenureFreehold:       "freehold",
	TenureShareTransfer:  "share-transfer",
	TenureFlyingFreehold: "flying-freehold",
}

var tenureFromString = map[string]Tenure{
	"not-applicable":  TenureNotApplicable,
	"freehold":        TenureFreehold,
	"share-transfer":  TenureShareTransfer,
	"flying-freehold": TenureFlyingFreehold,
}

// String returns the string representation of a Tenure.
func (t Tenure) String() string {
	if s, ok := tenureStrings[t]; ok {
		return s
	}
	return ""
}

// ParseTenure parses a string to a Tenure value.
func ParseTenure(s string) Tenure {
	if t, ok := tenureFromString[s]; ok {
		return t
	}
	return TenureNotApplicable
}

// PropertyType string mappings
var propertyTypeStrings = map[PropertyType]string{
	PropertyTypeHouse:        "house",
	PropertyTypeApartment:    "apartment",
	PropertyTypeDuplex:       "duplex",
	PropertyTypeStudio:       "studio",
	PropertyTypeParkingSpace: "parking-space",
}

var propertyTypeFromString = map[string]PropertyType{
	"house":         PropertyTypeHouse,
	"apartment":     PropertyTypeApartment,
	"duplex":        PropertyTypeDuplex,
	"studio":        PropertyTypeStudio,
	"parking-space": PropertyTypeParkingSpace,
}

// String returns the string representation of a PropertyType.
func (pt PropertyType) String() string {
	if s, ok := propertyTypeStrings[pt]; ok {
		return s
	}
	return ""
}

// ParsePropertyType parses a string to a PropertyType value.
func ParsePropertyType(s string) PropertyType {
	if pt, ok := propertyTypeFromString[s]; ok {
		return pt
	}
	return PropertyTypeHouse
}

// PropertyTypeDisplayName returns a human-readable label for the property type.
func (pt PropertyType) DisplayName() string {
	displayNames := map[PropertyType]string{
		PropertyTypeHouse:        "House",
		PropertyTypeApartment:    "Apartment",
		PropertyTypeDuplex:       "Duplex",
		PropertyTypeStudio:       "Studio",
		PropertyTypeParkingSpace: "Parking Space",
	}
	if s, ok := displayNames[pt]; ok {
		return s
	}
	return "House"
}

// PropertyStyle string mappings
var propertyStyleStrings = map[PropertyStyle]string{
	PropertyStyleDetached:                "detached",
	PropertyStyleSemiDetached:            "semi-detached",
	PropertyStyleTerraced:                "terraced",
	PropertyStyleGarageLinked:            "garage-linked",
	PropertyStyleEndTerraced:             "end-terraced",
	PropertyStyleBungalow:                "bungalow",
	PropertyStyleFlattedDwelling:         "flatted-dwelling",
	PropertyStyleLoftStyle:               "loft-style",
	PropertyStyleSecureUnderCoverParking: "secure-under-cover-parking",
	PropertyStyleOpenParking:             "open-parking",
}

var propertyStyleFromString = map[string]PropertyStyle{
	"detached":                   PropertyStyleDetached,
	"semi-detached":              PropertyStyleSemiDetached,
	"terraced":                   PropertyStyleTerraced,
	"garage-linked":              PropertyStyleGarageLinked,
	"end-terraced":               PropertyStyleEndTerraced,
	"bungalow":                   PropertyStyleBungalow,
	"flatted-dwelling":           PropertyStyleFlattedDwelling,
	"loft-style":                 PropertyStyleLoftStyle,
	"secure-under-cover-parking": PropertyStyleSecureUnderCoverParking,
	"open-parking":               PropertyStyleOpenParking,
}

// String returns the string representation of a PropertyStyle.
func (ps PropertyStyle) String() string {
	if s, ok := propertyStyleStrings[ps]; ok {
		return s
	}
	return ""
}

// DisplayName returns a human-readable label for the property style.
func (ps PropertyStyle) DisplayName() string {
	displayNames := map[PropertyStyle]string{
		PropertyStyleDetached:                "Detached",
		PropertyStyleSemiDetached:            "Semi-Detached",
		PropertyStyleTerraced:                "Terraced",
		PropertyStyleGarageLinked:            "Garage-Linked",
		PropertyStyleEndTerraced:             "End Terraced",
		PropertyStyleBungalow:                "Bungalow",
		PropertyStyleFlattedDwelling:         "Flatted Dwelling",
		PropertyStyleLoftStyle:               "Loft Style",
		PropertyStyleSecureUnderCoverParking: "Secure Under Cover Parking",
		PropertyStyleOpenParking:             "Open Parking",
	}
	if s, ok := displayNames[ps]; ok {
		return s
	}
	return "Detached"
}

// ParsePropertyStyle parses a string to a PropertyStyle value.
func ParsePropertyStyle(s string) PropertyStyle {
	if ps, ok := propertyStyleFromString[s]; ok {
		return ps
	}
	return PropertyStyleDetached
}

// PetPolicy string mappings
var petPolicyStrings = map[PetPolicy]string{
	PetPolicyAllowed:       "allowed",
	PetPolicyNotAllowed:    "not-allowed",
	PetPolicyNotApplicable: "not-applicable",
	PetPolicyNegotiable:    "negotiable",
}

var petPolicyFromString = map[string]PetPolicy{
	"allowed":        PetPolicyAllowed,
	"not-allowed":    PetPolicyNotAllowed,
	"not-applicable": PetPolicyNotApplicable,
	"negotiable":     PetPolicyNegotiable,
}

// String returns the string representation of a PetPolicy.
func (pp PetPolicy) String() string {
	if s, ok := petPolicyStrings[pp]; ok {
		return s
	}
	return ""
}

// LeaseTerm string mappings
var leaseTermStrings = map[LeaseTerm]string{
	LeaseTermNotApplicable: "not-applicable",
	LeaseTerm6Months:       "6-months",
	LeaseTerm9Months:       "9-months",
	LeaseTerm1Year:         "1-year",
	LeaseTerm2Years:        "2-years",
	LeaseTerm3Years:        "3-years",
}

var leaseTermFromString = map[string]LeaseTerm{
	"not-applicable": LeaseTermNotApplicable,
	"6-months":       LeaseTerm6Months,
	"9-months":       LeaseTerm9Months,
	"1-year":         LeaseTerm1Year,
	"2-years":        LeaseTerm2Years,
	"3-years":        LeaseTerm3Years,
}

// String returns the string representation of a LeaseTerm.
func (lt LeaseTerm) String() string {
	if s, ok := leaseTermStrings[lt]; ok {
		return s
	}
	return ""
}

// DisplayName returns a human-readable label for the lease term.
func (lt LeaseTerm) DisplayName() string {
	displayNames := map[LeaseTerm]string{
		LeaseTermNotApplicable: "Not Applicable",
		LeaseTerm6Months:       "6 Months",
		LeaseTerm9Months:       "9 Months",
		LeaseTerm1Year:         "1 Year",
		LeaseTerm2Years:        "2 Years",
		LeaseTerm3Years:        "3 Years",
	}
	if s, ok := displayNames[lt]; ok {
		return s
	}
	return "Not Applicable"
}

// ParsePetPolicy parses a string to a PetPolicy value.
func ParsePetPolicy(s string) PetPolicy {
	if pp, ok := petPolicyFromString[s]; ok {
		return pp
	}
	return PetPolicyNotAllowed
}

// PriceType string mappings
var priceTypeStrings = map[PriceType]string{
	PriceTypeAsking:                  "asking",
	PriceTypeOffersOver:              "offers-over",
	PriceTypeFixed:                   "fixed",
	PriceTypePOA:                     "poa",
	PriceTypeSaleByTender:            "sale-by-tender",
	PriceTypeGuidePrice:              "guide-price",
	PriceTypeAndiumSchemeAskingPrice: "andium-scheme-asking-price",
}

var priceTypeFromString = map[string]PriceType{
	"asking":                     PriceTypeAsking,
	"offers-over":                PriceTypeOffersOver,
	"fixed":                      PriceTypeFixed,
	"poa":                        PriceTypePOA,
	"sale-by-tender":             PriceTypeSaleByTender,
	"guide-price":                PriceTypeGuidePrice,
	"andium-scheme-asking-price": PriceTypeAndiumSchemeAskingPrice,
}

// String returns the string representation of a PriceType.
func (pt PriceType) String() string {
	if s, ok := priceTypeStrings[pt]; ok {
		return s
	}
	return ""
}

// DisplayName returns a human-readable label for the price type.
func (pt PriceType) DisplayName() string {
	displayNames := map[PriceType]string{
		PriceTypeAsking:                  "Asking",
		PriceTypeOffersOver:              "Offers Over",
		PriceTypeFixed:                   "Fixed",
		PriceTypePOA:                     "POA",
		PriceTypeSaleByTender:            "Sale by Tender",
		PriceTypeGuidePrice:              "Guide Price",
		PriceTypeAndiumSchemeAskingPrice: "Andium Scheme Asking Price",
	}
	if s, ok := displayNames[pt]; ok {
		return s
	}
	return "Asking"
}

// ParsePriceType parses a string to a PriceType value.
func ParsePriceType(s string) PriceType {
	if pt, ok := priceTypeFromString[s]; ok {
		return pt
	}
	return PriceTypeAsking
}

// MatchesPropertyRefNo returns true if the property reference number matches.
func (p PropertyData) MatchesPropertyRefNo(refNo string) bool {
	return p.PropertyRefNo.Equals(refNo)
}

// SlugString returns the slug as a string.
func (p PropertyData) SlugString() string {
	return p.Slug.String()
}

// MatchesSlug returns true if the slug matches.
func (p PropertyData) MatchesSlug(slug string) bool {
	return p.Slug.String() == slug
}

// IsListingType returns true if the listing type matches.
func (p PropertyData) IsListingType(lt ListingType) bool {
	return p.ListingType.Equals(lt)
}

// IsPropertyStatus returns true if the property status matches.
func (p PropertyData) IsPropertyStatus(ps PropertyStatus) bool {
	return p.PropertyStatus.Equals(ps)
}

// IsQualifications returns true if the qualifications match.
func (p PropertyData) IsQualifications(q Qualifications) bool {
	return p.Qualifications.Equals(q)
}

// IsPetPolicy returns true if the pet policy matches.
func (p PropertyData) IsPetPolicy(policy PetPolicy) bool {
	return p.PetPolicy.Equals(policy)
}

// IsVisibleInListings returns true if this property should appear in listings,
// recommendations, feeds, and other discovery surfaces.
func (p PropertyData) IsVisibleInListings() bool {
	return p.ShowInListings.Bool()
}

// HasUpcomingOpenViewing returns true if the property has an open viewing
// with a date set that has not yet passed. The Enabled flag is treated as
// an implicit "yes" once a date is set — agents schedule viewings in advance
// and expect them to surface automatically as the date approaches.
func (p PropertyData) HasUpcomingOpenViewing() bool {
	if p.OpenViewing.Data.Date.IsZero() {
		return false
	}
	viewingDate := p.OpenViewing.Data.Date.Time()
	endOfDay := time.Date(viewingDate.Year(), viewingDate.Month(), viewingDate.Day(), 23, 59, 59, 0, viewingDate.Location())
	return !time.Now().After(endOfDay)
}

// OpenViewing accessor methods (delegate to embedded data)
func (p PropertyData) OpenViewingEnabled() bool {
	return p.OpenViewing.Data.Enabled.Bool()
}

func (p PropertyData) OpenViewingDateString() string {
	return p.OpenViewing.Data.Date.String()
}

func (p PropertyData) OpenViewingTimeString() string {
	return p.OpenViewing.Data.Time.String()
}

func (p PropertyData) OpenViewingHasAgent() bool {
	return p.OpenViewing.Data.ViewingAgent.HasItem()
}

func (p PropertyData) OpenViewingGetAgent() TeamMember {
	return p.OpenViewing.Data.ViewingAgent.Get()
}

// HasListingAgent reports whether a listing agent has been assigned to this
// property.
func (p PropertyData) HasListingAgent() bool {
	return p.ListingAgent.HasItem()
}

// GetListingAgent returns the assigned listing agent. Callers must check
// HasListingAgent first.
func (p PropertyData) GetListingAgent() TeamMember {
	return p.ListingAgent.Get()
}

// RoomSetup accessor methods (delegate to embedded data)
func (p PropertyData) RoomSetupBedroomsInt() int {
	return p.RoomSetup.Data.Bedrooms.Int()
}

func (p PropertyData) RoomSetupBathroomsInt() int {
	return p.RoomSetup.Data.Bathrooms.Int()
}

func (p PropertyData) RoomSetupParkingInt() int {
	return p.RoomSetup.Data.Parking.Int()
}

func (p PropertyData) RoomSetupReceptionsInt() int {
	return p.RoomSetup.Data.Receptions.Int()
}

// PlanningPermission accessor methods (delegate to embedded data)
func (p PropertyData) PlanningPermissionDescription() string {
	return p.PlanningPermission.Data.Description.String()
}

func (p PropertyData) PlanningPermissionURL() string {
	return p.PlanningPermission.Data.URL.String()
}

// PrimarySchoolCatchment accessor methods
func (p PropertyData) HasPrimarySchoolCatchment() bool {
	return p.PrimarySchoolCatchment.HasItem()
}

func (p PropertyData) GetPrimarySchoolCatchment() PrimarySchoolCatchment {
	return p.PrimarySchoolCatchment.Get()
}

// SecondarySchoolCatchment accessor methods
func (p PropertyData) HasSecondarySchoolCatchment() bool {
	return p.SecondarySchoolCatchment.HasItem()
}

func (p PropertyData) GetSecondarySchoolCatchment() SecondarySchoolCatchment {
	return p.SecondarySchoolCatchment.Get()
}
