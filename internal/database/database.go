// Package database provides access to content data for the nd-estates-website.
//
// This package acts as a bridge between the application and content sources.
// When the CMS content service is available, data is fetched from Politepages.
// Otherwise, it falls back to dummy data for development and testing.
package database

import (
	"context"
	"errors"
	"log"
	"math"
	"net/url"
	"sync"
	"time"

	"nd-estates-website/internal/content"
	"nd-estates-website/internal/dto"
	"nd-estates-website/internal/filters"
)

// Cached filtered dummy properties to avoid repeated allocations.
var (
	dummySaleProperties []dto.PropertyData

	dummySalePropertiesOnce sync.Once

	dummyRentProperties []dto.PropertyData

	dummyRentPropertiesOnce sync.Once
)

// getDummySaleProperties returns cached sale properties from dummy data.
func getDummySaleProperties() []dto.PropertyData {
	dummySalePropertiesOnce.Do(func() {
		dummySaleProperties = filterPropertiesByListingType(getDummyProperties(), "sale")
	})
	return dummySaleProperties
}

// getDummyRentProperties returns cached rent properties from dummy data.
func getDummyRentProperties() []dto.PropertyData {
	dummyRentPropertiesOnce.Do(func() {
		dummyRentProperties = filterPropertiesByListingType(getDummyProperties(), "rent")
	})
	return dummyRentProperties
}

// defaultTimeout is the timeout for CMS fetch operations.
const defaultTimeout = 10 * time.Second

// GetArticlesWithContext returns all articles using the provided context.
// Attempts to fetch from CMS first, falls back to dummy data.
// The context can control force static mode via content.SetForceStaticMode().
func GetArticlesWithContext(ctx context.Context) []dto.Article {
	if content.IsAvailableWithContext(ctx) {
		fetchCtx, cancel := context.WithTimeout(ctx, defaultTimeout)
		defer cancel()

		articles, err := content.GetArticles(fetchCtx)
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				log.Printf("Warning: Failed to fetch articles from CMS, using dummy data: %v", err)
			}
			return getDummyArticles()
		}
		return articles
	}
	return getDummyArticles()
}

// GetArticles returns all articles.
// Attempts to fetch from CMS first, falls back to dummy data.
func GetArticles() []dto.Article {
	return GetArticlesWithContext(context.Background())
}

// GetArticleBySlugWithContext returns an article by its slug using the provided context.
// Attempts to fetch from CMS first, falls back to searching dummy data.
// The context can control force static mode via content.SetForceStaticMode().
func GetArticleBySlugWithContext(ctx context.Context, slug string) (dto.Article, bool) {
	if content.IsAvailableWithContext(ctx) {
		fetchCtx, cancel := context.WithTimeout(ctx, defaultTimeout)
		defer cancel()

		article, err := content.GetArticleBySlug(fetchCtx, slug)
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				log.Printf("Warning: Failed to fetch article %q from CMS, searching dummy data: %v", slug, err)
			}
			return findDummyArticleBySlug(slug)
		}
		return *article, true
	}
	return findDummyArticleBySlug(slug)
}

// GetArticleBySlug returns an article by its slug.
// Attempts to fetch from CMS first, falls back to searching dummy data.
func GetArticleBySlug(slug string) (dto.Article, bool) {
	return GetArticleBySlugWithContext(context.Background(), slug)
}

// GetPropertiesWithContext returns all properties using the provided context.
// Attempts to fetch from CMS first, falls back to dummy data.
// The context can control force static mode via content.SetForceStaticMode().
func GetPropertiesWithContext(ctx context.Context) []dto.PropertyData {
	if content.IsAvailableWithContext(ctx) {
		fetchCtx, cancel := context.WithTimeout(ctx, defaultTimeout)
		defer cancel()

		properties, err := content.GetProperties(fetchCtx)
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				log.Printf("Warning: Failed to fetch properties from CMS, using dummy data: %v", err)
			}
			return getDummyProperties()
		}
		return properties
	}
	return getDummyProperties()
}

// GetProperties returns all properties.
// Attempts to fetch from CMS first, falls back to dummy data.
func GetProperties() []dto.PropertyData {
	return GetPropertiesWithContext(context.Background())
}

// GetPropertiesForSaleWithContext returns properties with listing type "sale" using the provided context.
// The context can control force static mode via content.SetForceStaticMode().
func GetPropertiesForSaleWithContext(ctx context.Context) []dto.PropertyData {
	if content.IsAvailableWithContext(ctx) {
		fetchCtx, cancel := context.WithTimeout(ctx, defaultTimeout)
		defer cancel()

		properties, err := content.GetPropertiesByListingType(fetchCtx, "sale")
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				log.Printf("Warning: Failed to fetch sale properties from CMS, filtering dummy data: %v", err)
			}
			return getDummySaleProperties()
		}
		return properties
	}
	return getDummySaleProperties()
}

// GetPropertiesForSale returns properties with listing type "sale".
func GetPropertiesForSale() []dto.PropertyData {
	return GetPropertiesForSaleWithContext(context.Background())
}

// GetPropertiesForRentWithContext returns properties with listing type "rent" using the provided context.
// The context can control force static mode via content.SetForceStaticMode().
func GetPropertiesForRentWithContext(ctx context.Context) []dto.PropertyData {
	if content.IsAvailableWithContext(ctx) {
		fetchCtx, cancel := context.WithTimeout(ctx, defaultTimeout)
		defer cancel()

		properties, err := content.GetPropertiesByListingType(fetchCtx, "rent")
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				log.Printf("Warning: Failed to fetch rental properties from CMS, filtering dummy data: %v", err)
			}
			return getDummyRentProperties()
		}
		return properties
	}
	return getDummyRentProperties()
}

// GetPropertiesForRent returns properties with listing type "rent".
func GetPropertiesForRent() []dto.PropertyData {
	return GetPropertiesForRentWithContext(context.Background())
}

// GetPropertiesPaginatedWithContext fetches properties with CMS-side filtering and pagination using the provided context.
// Handles CMS connection and fallback to dummy data with client-side filtering.
// The context can control force static mode via content.SetForceStaticMode().
func GetPropertiesPaginatedWithContext(
	ctx context.Context,
	listingType string,
	queryParams url.Values,
	page int,
	pageSize int,
) *content.PaginatedPropertyResult {
	if content.IsAvailableWithContext(ctx) {
		fetchCtx, cancel := context.WithTimeout(ctx, defaultTimeout)
		defer cancel()

		result, err := content.GetPropertiesPaginated(fetchCtx, listingType, queryParams, page, pageSize)
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				log.Printf("Warning: Failed to fetch paginated properties from CMS: %v", err)
			}

			return paginateDummyProperties(listingType, queryParams, page, pageSize)
		}
		return result
	}

	return paginateDummyProperties(listingType, queryParams, page, pageSize)
}

// GetPropertiesPaginated fetches properties with CMS-side filtering and pagination.
// Handles CMS connection and fallback to dummy data with client-side filtering.
func GetPropertiesPaginated(
	listingType string,
	queryParams url.Values,
	page int,
	pageSize int,
) *content.PaginatedPropertyResult {
	return GetPropertiesPaginatedWithContext(context.Background(), listingType, queryParams, page, pageSize)
}

// paginateDummyProperties applies filters and pagination to dummy data.
// This is the fallback when CMS is unavailable.
func paginateDummyProperties(
	listingType string,
	queryParams url.Values,
	page int,
	pageSize int,
) *content.PaginatedPropertyResult {

	var baseProperties []dto.PropertyData
	switch listingType {
	case "sale":
		baseProperties = getDummySaleProperties()
	case "rent":
		baseProperties = getDummyRentProperties()
	default:
		baseProperties = getDummyProperties()
	}

	propertyFilters := filters.ParsePropertyFiltersPooled(queryParams)
	filtered := filters.ApplyPropertyFiltersPtr(baseProperties, propertyFilters)
	filters.PutPropertyFilters(propertyFilters)

	totalItems := len(filtered)
	totalPages := int(math.Ceil(float64(totalItems) / float64(pageSize)))

	if page < 1 {
		page = 1
	}
	if page > totalPages && totalPages > 0 {
		page = totalPages
	}

	startIdx := (page - 1) * pageSize
	endIdx := startIdx + pageSize
	if startIdx >= totalItems {
		startIdx = 0
		endIdx = 0
	}
	if endIdx > totalItems {
		endIdx = totalItems
	}

	pageProperties := filtered[startIdx:endIdx]

	return &content.PaginatedPropertyResult{
		Properties:  pageProperties,
		TotalItems:  totalItems,
		CurrentPage: page,
		TotalPages:  totalPages,
		PageSize:    pageSize,
		HasNextPage: page < totalPages,
		HasPrevPage: page > 1,
	}
}

// GetPropertyBySlugWithContext returns a property by its URL slug using the provided context.
// Attempts to fetch from CMS first, falls back to searching dummy data.
// The context can control force static mode via content.SetForceStaticMode().
func GetPropertyBySlugWithContext(ctx context.Context, slug string) (dto.PropertyData, bool) {
	if content.IsAvailableWithContext(ctx) {
		fetchCtx, cancel := context.WithTimeout(ctx, defaultTimeout)
		defer cancel()

		property, err := content.GetPropertyBySlug(fetchCtx, slug)
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				log.Printf("Warning: Failed to fetch property %q from CMS, searching dummy data: %v", slug, err)
			}
			return findDummyPropertyBySlug(slug)
		}
		return *property, true
	}
	return findDummyPropertyBySlug(slug)
}

// GetPropertyBySlug returns a property by its URL slug.
// Attempts to fetch from CMS first, falls back to searching dummy data.
func GetPropertyBySlug(slug string) (dto.PropertyData, bool) {
	return GetPropertyBySlugWithContext(context.Background(), slug)
}

// GetTeamMembersWithContext returns all team members using the provided context.
// Attempts to fetch from CMS first, falls back to dummy data.
// The context can control force static mode via content.SetForceStaticMode().
func GetTeamMembersWithContext(ctx context.Context) []dto.TeamMember {
	if content.IsAvailableWithContext(ctx) {
		fetchCtx, cancel := context.WithTimeout(ctx, defaultTimeout)
		defer cancel()

		members, err := content.GetTeamMembers(fetchCtx)
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				log.Printf("Warning: Failed to fetch team members from CMS, using dummy data: %v", err)
			}
			return getDummyTeamMembers()
		}
		return members
	}
	return getDummyTeamMembers()
}

// GetTeamMembers returns all team members.
// Attempts to fetch from CMS first, falls back to dummy data.
func GetTeamMembers() []dto.TeamMember {
	return GetTeamMembersWithContext(context.Background())
}

// GetTeamMemberBySlugWithContext returns a team member by their slug using the provided context.
// Attempts to fetch from CMS first, falls back to searching dummy data.
// The context can control force static mode via content.SetForceStaticMode().
func GetTeamMemberBySlugWithContext(ctx context.Context, slug string) (dto.TeamMember, bool) {
	if content.IsAvailableWithContext(ctx) {
		fetchCtx, cancel := context.WithTimeout(ctx, defaultTimeout)
		defer cancel()

		member, err := content.GetTeamMemberBySlug(fetchCtx, slug)
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				log.Printf("Warning: Failed to fetch team member %q from CMS, searching dummy data: %v", slug, err)
			}
			return findDummyTeamMemberBySlug(slug)
		}
		return *member, true
	}
	return findDummyTeamMemberBySlug(slug)
}

// GetTeamMemberBySlug returns a team member by their slug.
// Attempts to fetch from CMS first, falls back to searching dummy data.
func GetTeamMemberBySlug(slug string) (dto.TeamMember, bool) {
	return GetTeamMemberBySlugWithContext(context.Background(), slug)
}

// GetServicesWithContext returns all services using the provided context.
// Attempts to fetch from CMS first, falls back to dummy data.
// The context can control force static mode via content.SetForceStaticMode().
func GetServicesWithContext(ctx context.Context) []dto.Service {
	if content.IsAvailableWithContext(ctx) {
		fetchCtx, cancel := context.WithTimeout(ctx, defaultTimeout)
		defer cancel()

		services, err := content.GetServices(fetchCtx)
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				log.Printf("Warning: Failed to fetch services from CMS, using dummy data: %v", err)
			}
			return getDummyServices()
		}
		return services
	}
	return getDummyServices()
}

// GetServices returns all services.
// Attempts to fetch from CMS first, falls back to dummy data.
func GetServices() []dto.Service {
	return GetServicesWithContext(context.Background())
}

// GetServiceBySlugWithContext returns a service by its slug using the provided context.
// Attempts to fetch from CMS first, falls back to searching dummy data.
// The context can control force static mode via content.SetForceStaticMode().
func GetServiceBySlugWithContext(ctx context.Context, slug string) (dto.Service, bool) {
	if content.IsAvailableWithContext(ctx) {
		fetchCtx, cancel := context.WithTimeout(ctx, defaultTimeout)
		defer cancel()

		service, err := content.GetServiceBySlug(fetchCtx, slug)
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				log.Printf("Warning: Failed to fetch service %q from CMS, searching dummy data: %v", slug, err)
			}
			return findDummyServiceBySlug(slug)
		}
		return *service, true
	}
	return findDummyServiceBySlug(slug)
}

// GetServiceBySlug returns a service by its slug.
// Attempts to fetch from CMS first, falls back to searching dummy data.
func GetServiceBySlug(slug string) (dto.Service, bool) {
	return GetServiceBySlugWithContext(context.Background(), slug)
}

// GetSiteTextWithContext returns the site text using the provided context.
// Attempts to fetch from CMS first, falls back to dummy data.
func GetSiteTextWithContext(ctx context.Context) dto.SiteText {
	if content.IsAvailableWithContext(ctx) {
		fetchCtx, cancel := context.WithTimeout(ctx, defaultTimeout)
		defer cancel()

		siteText, err := content.GetSiteText(fetchCtx)
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				log.Printf("Warning: Failed to fetch site text from CMS, using dummy data: %v", err)
			}
			return getDummySiteText()
		}
		return *siteText
	}
	return getDummySiteText()
}

// GetSiteText returns the site text.
// Attempts to fetch from CMS first, falls back to dummy data.
func GetSiteText() dto.SiteText {
	return GetSiteTextWithContext(context.Background())
}

// GetSimilarPropertiesWithContext fetches properties similar to the given one using the provided context.
// It excludes the current property and filters by listing type and price range.
// The context can control force static mode via content.SetForceStaticMode().
func GetSimilarPropertiesWithContext(ctx context.Context, excludeRefNo, listingType string, currentPrice, limit int) []dto.PropertyData {
	if content.IsAvailableWithContext(ctx) {
		fetchCtx, cancel := context.WithTimeout(ctx, defaultTimeout)
		defer cancel()

		properties, err := content.GetSimilarProperties(fetchCtx, excludeRefNo, listingType, currentPrice, limit)
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				log.Printf("Warning: Failed to fetch similar properties from CMS: %v", err)
			}
			return getSimilarDummyProperties(excludeRefNo, listingType, currentPrice, limit)
		}
		return properties
	}

	return getSimilarDummyProperties(excludeRefNo, listingType, currentPrice, limit)
}

// GetSimilarProperties fetches properties similar to the given one.
// It excludes the current property and filters by listing type and price range.
func GetSimilarProperties(excludeRefNo, listingType string, currentPrice, limit int) []dto.PropertyData {
	return GetSimilarPropertiesWithContext(context.Background(), excludeRefNo, listingType, currentPrice, limit)
}

// getSimilarDummyProperties filters dummy data to find similar properties.
// Uses ±50% price range and only falls back if fewer than 3 results found.
// Results are shuffled randomly before returning.
func getSimilarDummyProperties(excludeRefNo, listingType string, currentPrice, limit int) []dto.PropertyData {
	if limit < 1 {
		limit = 6
	}

	const minResultsBeforeFallback = 3
	allProperties := getDummyProperties()

	candidates := make([]dto.PropertyData, 0, limit+minResultsBeforeFallback)

	seen := make(map[string]struct{}, len(allProperties))
	seen[excludeRefNo] = struct{}{}

	priceMin := int(float64(currentPrice) * 0.50)
	priceMax := int(float64(currentPrice) * 1.50)

	for _, p := range allProperties {
		if !p.IsVisibleInListings() {
			continue
		}
		refNo := p.PropertyRefNo.String()
		if _, exists := seen[refNo]; exists {
			continue
		}
		if p.ListingType.String() != listingType {
			continue
		}
		price := p.PropertyPrice.Int()
		if currentPrice > 0 && (price < priceMin || price > priceMax) {
			continue
		}
		seen[refNo] = struct{}{}
		candidates = append(candidates, p)
	}

	if len(candidates) < minResultsBeforeFallback {
		for _, p := range allProperties {
			if !p.IsVisibleInListings() {
				continue
			}
			refNo := p.PropertyRefNo.String()
			if _, exists := seen[refNo]; exists {
				continue
			}
			if p.ListingType.String() != listingType {
				continue
			}
			seen[refNo] = struct{}{}
			candidates = append(candidates, p)
		}
	}

	shuffleProperties(candidates)

	if len(candidates) > limit {
		return candidates[:limit]
	}
	return candidates
}

// shuffleProperties randomly shuffles a slice of properties in place.
func shuffleProperties(properties []dto.PropertyData) {
	for i := len(properties) - 1; i > 0; i-- {
		j := int(time.Now().UnixNano()) % (i + 1)
		properties[i], properties[j] = properties[j], properties[i]
	}
}

// Helper functions for dummy data lookup

func findDummyArticleBySlug(slug string) (dto.Article, bool) {
	for _, a := range getDummyArticles() {
		if a.MatchesSlug(slug) {
			return a, true
		}
	}
	return dto.Article{}, false
}

func findDummyPropertyBySlug(slug string) (dto.PropertyData, bool) {
	for _, p := range getDummyProperties() {
		if p.MatchesSlug(slug) {
			return p, true
		}
	}
	return dto.PropertyData{}, false
}

func findDummyTeamMemberBySlug(slug string) (dto.TeamMember, bool) {
	for _, m := range getDummyTeamMembers() {
		if m.MatchesSlug(slug) {
			return m, true
		}
	}
	return dto.TeamMember{}, false
}

func findDummyServiceBySlug(slug string) (dto.Service, bool) {
	for _, s := range getDummyServices() {
		if s.MatchesSlug(slug) {
			return s, true
		}
	}
	return dto.Service{}, false
}

func filterPropertiesByListingType(properties []dto.PropertyData, listingType string) []dto.PropertyData {
	filtered := make([]dto.PropertyData, 0, len(properties))
	for _, p := range properties {
		if p.ListingType.String() == listingType {
			filtered = append(filtered, p)
		}
	}
	return filtered
}

// HasOpenViewingsWithContext returns true if there are any properties with open viewings enabled.
// Uses the provided context for CMS operations.
func HasOpenViewingsWithContext(ctx context.Context) bool {
	properties := GetPropertiesWithContext(ctx)
	for _, p := range properties {
		if !p.IsVisibleInListings() {
			continue
		}
		if p.HasUpcomingOpenViewing() {
			return true
		}
	}
	return false
}

// HasOpenViewings returns true if there are any properties with open viewings enabled.
func HasOpenViewings() bool {
	return HasOpenViewingsWithContext(context.Background())
}

// HasArticlesWithContext returns true if there are any articles available.
// Uses the provided context for CMS operations.
func HasArticlesWithContext(ctx context.Context) bool {
	articles := GetArticlesWithContext(ctx)
	return len(articles) > 0
}

// HasArticles returns true if there are any articles available.
func HasArticles() bool {
	return HasArticlesWithContext(context.Background())
}
