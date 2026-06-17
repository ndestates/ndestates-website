// Package content provides access to content from the Politepages CMS.
package content

import "piko.sh/piko/wdk/collection"

// PropertyListingProjection defines the fields needed for property listing cards.
// This significantly reduces payload size by excluding detail-only fields like
// property_overview, accommodation, floor_plan, and limiting images to just one.
//
// Fields included:
//   - title, slug, property_ref_no: For display and URL generation
//   - parish, property_status, listing_type: For badges and categorization
//   - property_price: For price display
//   - images: Limited to 1 for thumbnail
//   - qualifications: For qualification badge
//   - room_setup: For bedrooms/bathrooms/parking counts
//   - open_viewing: For open viewing badge
var PropertyListingProjection = &collection.FieldProjection{
	IncludeFields: []string{
		"title",
		"slug",
		"property_ref_no",
		"parish",
		"property_status",
		"listing_type",
		"property_price",
		"images",
		"qualifications",
		"room_setup",
		"open_viewing",
		"show_in_listings",
	},
	MaxArrayItems: 1, // Only need first image for listing cards
}

// PropertyDetailProjection is used when fetching full property details.
// Empty projection means all fields are included.
var PropertyDetailProjection *collection.FieldProjection = nil
