// Package filters provides property filtering functionality for the ND Estates website.
package filters

import (
	"net/url"
	"strconv"
	"strings"
	"sync"

	"nd-estates-website/internal/dto"
)

// propertyFiltersPool provides pooled PropertyFilters to reduce allocations.
var propertyFiltersPool = sync.Pool{
	New: func() any {
		return &PropertyFilters{
			Availability: make([]string, 0, 4),
			Features:     make([]string, 0, 8),
		}
	},
}

// GetPropertyFilters returns a pooled PropertyFilters instance.
// Callers must call PutPropertyFilters when done to return it to the pool.
func GetPropertyFilters() *PropertyFilters {
	return propertyFiltersPool.Get().(*PropertyFilters)
}

// PutPropertyFilters returns a PropertyFilters instance to the pool.
// The instance is reset before being returned to the pool.
func PutPropertyFilters(f *PropertyFilters) {
	if f == nil {
		return
	}

	f.Parish = ""
	f.Availability = f.Availability[:0]
	f.PriceMin = 0
	f.PriceMax = 0
	f.Bedrooms = 0
	f.Bathrooms = 0
	f.Parking = 0
	f.Features = f.Features[:0]
	propertyFiltersPool.Put(f)
}

// PropertyFilters holds the filter criteria from query parameters.
type PropertyFilters struct {
	Parish       string

	Availability []string

	PriceMin     int

	PriceMax     int

	Bedrooms     int

	Bathrooms    int

	Parking      int

	Features     []string
}

// IsEmpty returns true if no filters are set.
func (f *PropertyFilters) IsEmpty() bool {
	return f.Parish == "" &&
		len(f.Availability) == 0 &&
		f.PriceMin == 0 &&
		f.PriceMax == 0 &&
		f.Bedrooms == 0 &&
		f.Bathrooms == 0 &&
		f.Parking == 0 &&
		len(f.Features) == 0
}

// ParsePropertyFilters extracts and parses filter values from query parameters.
func ParsePropertyFilters(queryParams url.Values) PropertyFilters {
	filters := PropertyFilters{
		Parish:       queryParams.Get("parish"),
		Availability: parseMultiValue(queryParams.Get("availability")),
		PriceMin:     parsePrice(queryParams.Get("price_min")),
		PriceMax:     parsePrice(queryParams.Get("price_max")),
		Bedrooms:     parseInt(queryParams.Get("bedrooms"), 0),
		Bathrooms:    parseInt(queryParams.Get("bathrooms"), 0),
		Parking:      parseInt(queryParams.Get("parking"), 0),
		Features:     parseMultiValue(queryParams.Get("features")),
	}

	return filters
}

// ParsePropertyFiltersPooled extracts and parses filter values into a pooled PropertyFilters.
// Callers MUST call PutPropertyFilters when done to return it to the pool.
func ParsePropertyFiltersPooled(queryParams url.Values) *PropertyFilters {
	f := GetPropertyFilters()
	f.Parish = queryParams.Get("parish")
	f.PriceMin = parsePrice(queryParams.Get("price_min"))
	f.PriceMax = parsePrice(queryParams.Get("price_max"))
	f.Bedrooms = parseInt(queryParams.Get("bedrooms"), 0)
	f.Bathrooms = parseInt(queryParams.Get("bathrooms"), 0)
	f.Parking = parseInt(queryParams.Get("parking"), 0)

	if avail := parseMultiValue(queryParams.Get("availability")); avail != nil {
		f.Availability = append(f.Availability, avail...)
	}
	if features := parseMultiValue(queryParams.Get("features")); features != nil {
		f.Features = append(f.Features, features...)
	}

	return f
}

// ApplyPropertyFilters filters a slice of properties based on the given criteria.
// Returns a new slice containing only properties that match all filters.
func ApplyPropertyFilters(properties []dto.PropertyData, filters PropertyFilters) []dto.PropertyData {
	return ApplyPropertyFiltersPtr(properties, &filters)
}

// ApplyPropertyFiltersPtr filters a slice of properties based on the given criteria.
// Takes a pointer to avoid copying the filters struct.
// Returns the original slice if no filters are active, otherwise a new filtered slice.
func ApplyPropertyFiltersPtr(properties []dto.PropertyData, filters *PropertyFilters) []dto.PropertyData {
	if len(properties) == 0 {
		return properties
	}

	if filters.IsEmpty() {
		return properties
	}

	filtered := make([]dto.PropertyData, 0, len(properties))

	for _, property := range properties {
		if matchesFiltersPtr(property, filters) {
			filtered = append(filtered, property)
		}
	}

	return filtered
}

// matchesFilters checks if a single property matches all filter criteria.
func matchesFilters(property dto.PropertyData, filters PropertyFilters) bool {
	return matchesFiltersPtr(property, &filters)
}

// matchesFiltersPtr checks if a single property matches all filter criteria.
func matchesFiltersPtr(property dto.PropertyData, filters *PropertyFilters) bool {

	if filters.Parish != "" && property.Parish.Value.String() != filters.Parish {
		return false
	}

	if len(filters.Availability) > 0 {
		if !containsStatus(filters.Availability, property.PropertyStatus.Value.String()) {
			return false
		}
	}

	propertyPrice := property.PropertyPrice.Int()
	if filters.PriceMin > 0 && propertyPrice < filters.PriceMin {
		return false
	}
	if filters.PriceMax > 0 && propertyPrice > filters.PriceMax {
		return false
	}

	if filters.Bedrooms > 0 && property.RoomSetupBedroomsInt() < filters.Bedrooms {
		return false
	}
	if filters.Bathrooms > 0 && property.RoomSetupBathroomsInt() < filters.Bathrooms {
		return false
	}
	if filters.Parking > 0 && property.RoomSetupParkingInt() < filters.Parking {
		return false
	}

	if len(filters.Features) > 0 {
		if !containsFeatures(property, filters.Features) {
			return false
		}
	}

	return true
}

// parsePrice converts a price string like "200k", "1m" to an integer value.
// Returns 0 if the string is empty or invalid.
func parsePrice(priceStr string) int {
	priceStr = strings.TrimSpace(strings.ToLower(priceStr))
	if priceStr == "" {
		return 0
	}

	if strings.HasSuffix(priceStr, "k") {
		numStr := strings.TrimSuffix(priceStr, "k")
		if num, err := strconv.Atoi(numStr); err == nil {
			return num * 1000
		}
	}

	if strings.HasSuffix(priceStr, "m") {
		numStr := strings.TrimSuffix(priceStr, "m")
		if num, err := strconv.ParseFloat(numStr, 64); err == nil {
			return int(num * 1000000)
		}
	}

	if num, err := strconv.Atoi(priceStr); err == nil {
		return num
	}

	return 0
}

// parseInt converts a string to an integer, returning the default value if invalid.
func parseInt(s string, defaultVal int) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return defaultVal
	}

	if val, err := strconv.Atoi(s); err == nil {
		return val
	}

	return defaultVal
}

// parseMultiValue splits a comma-separated string into a slice of trimmed values.
// Returns nil if the input is empty (nil is cheaper than empty slice allocation).
func parseMultiValue(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}

	if !strings.Contains(s, ",") {
		return []string{s}
	}

	count := strings.Count(s, ",") + 1
	result := make([]string, 0, count)
	start := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == ',' {
			if trimmed := strings.TrimSpace(s[start:i]); trimmed != "" {
				result = append(result, trimmed)
			}
			start = i + 1
		}
	}
	return result
}

// containsStatus checks if a status value is in the list of allowed statuses.
func containsStatus(statuses []string, status string) bool {
	for _, s := range statuses {
		if s == status {
			return true
		}
	}
	return false
}

// containsFeatures checks if the property description contains all specified features.
// Searches in both PropertyOverview and Accommodation rich text fields.
func containsFeatures(property dto.PropertyData, features []string) bool {
	if len(features) == 0 {
		return true
	}

	overviewText := property.PropertyOverview.String()
	accommodationText := property.Accommodation.String()

	for _, feature := range features {
		feature = strings.TrimSpace(feature)
		if feature == "" {
			continue
		}

		if !containsFold(overviewText, feature) && !containsFold(accommodationText, feature) {
			return false
		}
	}

	return true
}

// containsFold reports whether substr is within s (case-insensitive, allocation-free).
func containsFold(s, substr string) bool {
	if substr == "" {
		return true
	}
	for i := 0; i+len(substr) <= len(s); i++ {
		if strings.EqualFold(s[i:i+len(substr)], substr) {
			return true
		}
	}
	return false
}
