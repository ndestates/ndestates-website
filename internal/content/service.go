// Package content provides access to content from the Politepages CMS.
//
// This package wraps the piko_provider to fetch content items and map them
// to the application's DTOs. It provides a unified interface for accessing
// CMS content with fallback to dummy data when the CMS is unavailable.
package content

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"nd-estates-website/internal/dto"

	"github.com/politepixels/politepages-piko/piko_provider"
	"piko.sh/piko/wdk/collection"
)

// Service provides access to CMS content.
type Service struct {
	provider *piko_provider.RuntimeProvider

	config   *piko_provider.Config

	timeout  time.Duration

	mu       sync.RWMutex
}

// contextKey is used for storing request-scoped values in context.
type contextKey int

const (
	forceStaticModeKey contextKey = iota
)

var (
	globalService    *Service

	serviceOnce      sync.Once

	globalStaticMode bool
)

// SetGlobalStaticMode enables static mode globally without per-request context allocation.
// This is more efficient than SetForceStaticMode for scenarios where all requests should use dummy data.
func SetGlobalStaticMode(enabled bool) {
	globalStaticMode = enabled
}

// IsGlobalStaticMode returns true if global static mode is enabled.
func IsGlobalStaticMode() bool {
	return globalStaticMode
}

// SetForceStaticMode returns a new context with force static mode enabled.
// When force static mode is enabled, the content service will be treated as
// unavailable, causing all database operations to fall back to dummy data.
func SetForceStaticMode(ctx context.Context) context.Context {
	return context.WithValue(ctx, forceStaticModeKey, true)
}

// IsForceStaticMode checks if force static mode is enabled in the given context.
func IsForceStaticMode(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	val, _ := ctx.Value(forceStaticModeKey).(bool)
	return val
}

// Init initialises the global content service with the provided configuration.
// This should be called once during application startup.
func Init(config *piko_provider.Config) error {
	var initErr error
	serviceOnce.Do(func() {
		provider, err := piko_provider.NewRuntimeProvider(config)
		if err != nil {
			initErr = fmt.Errorf("creating runtime provider: %w", err)
			return
		}

		globalService = &Service{
			provider: provider,
			config:   config,
			timeout:  config.Timeout,
		}
	})
	return initErr
}

// InitFromProvider initialises the global content service from an existing Provider.
// This is more efficient as it shares the gRPC connection.
func InitFromProvider(provider *piko_provider.Provider, config *piko_provider.Config) {
	serviceOnce.Do(func() {
		globalService = &Service{
			provider: piko_provider.NewRuntimeProviderFromProvider(provider),
			config:   config,
			timeout:  config.Timeout,
		}
	})
}

// Close closes the content service and releases resources.
func Close() error {
	if globalService != nil && globalService.provider != nil {
		return globalService.provider.Close()
	}
	return nil
}

// IsAvailable returns true if the content service is initialised and ready.
func IsAvailable() bool {
	return IsAvailableWithContext(context.Background())
}

// IsAvailableWithContext returns true if the content service is initialised and ready,
// and force static mode is not enabled in the context.
func IsAvailableWithContext(ctx context.Context) bool {

	if globalStaticMode {
		return false
	}

	if IsForceStaticMode(ctx) {
		return false
	}
	return globalService != nil && globalService.provider != nil
}

// GetArticles fetches all articles from the CMS.
func GetArticles(ctx context.Context) ([]dto.Article, error) {
	if !IsAvailableWithContext(ctx) {
		return nil, fmt.Errorf("content service not initialised")
	}

	ctx, cancel := context.WithTimeout(ctx, globalService.timeout)
	defer cancel()

	var articles []dto.Article
	err := globalService.provider.Fetch(ctx, "articles", nil, &articles)
	if err != nil {
		return nil, fmt.Errorf("fetching articles: %w", err)
	}

	return articles, nil
}

// GetArticleBySlug fetches a single article by its slug.
func GetArticleBySlug(ctx context.Context, slug string) (*dto.Article, error) {
	if !IsAvailableWithContext(ctx) {
		return nil, fmt.Errorf("content service not initialised")
	}

	ctx, cancel := context.WithTimeout(ctx, globalService.timeout)
	defer cancel()

	var article dto.Article
	err := globalService.provider.FetchOne(ctx, piko_provider.FetchOneQuery{
		CollectionName: "articles",
		Slug:           slug,
	}, &article)
	if err != nil {
		return nil, fmt.Errorf("fetching article %q: %w", slug, err)
	}

	return &article, nil
}

// GetProperties fetches all properties from the CMS.
func GetProperties(ctx context.Context) ([]dto.PropertyData, error) {
	if !IsAvailableWithContext(ctx) {
		return nil, fmt.Errorf("content service not initialised")
	}

	ctx, cancel := context.WithTimeout(ctx, globalService.timeout)
	defer cancel()

	var properties []dto.PropertyData
	opts := &collection.FetchOptions{}
	err := globalService.provider.Fetch(ctx, "properties", opts, &properties)
	if err != nil {
		return nil, fmt.Errorf("fetching properties: %w", err)
	}

	return properties, nil
}

// GetPropertiesByListingType fetches properties filtered by listing type (sale/rent).
func GetPropertiesByListingType(ctx context.Context, listingType string) ([]dto.PropertyData, error) {
	if !IsAvailableWithContext(ctx) {
		return nil, fmt.Errorf("content service not initialised")
	}

	ctx, cancel := context.WithTimeout(ctx, globalService.timeout)
	defer cancel()

	var properties []dto.PropertyData
	opts := &collection.FetchOptions{
		Filters: map[string]any{
			"listing_type": listingType,
		},
	}
	err := globalService.provider.Fetch(ctx, "properties", opts, &properties)
	if err != nil {
		return nil, fmt.Errorf("fetching properties by listing type %q: %w", listingType, err)
	}

	return properties, nil
}

// GetPropertyBySlug fetches a single property by its slug (reference number).
func GetPropertyBySlug(ctx context.Context, slug string) (*dto.PropertyData, error) {
	if !IsAvailableWithContext(ctx) {
		return nil, fmt.Errorf("content service not initialised")
	}

	ctx, cancel := context.WithTimeout(ctx, globalService.timeout)
	defer cancel()

	var property dto.PropertyData
	err := globalService.provider.FetchOne(ctx, piko_provider.FetchOneQuery{
		CollectionName: "properties",
		Slug:           slug,
	}, &property)
	if err != nil {
		return nil, fmt.Errorf("fetching property %q: %w", slug, err)
	}

	return &property, nil
}

// GetTeamMembers fetches all team members from the CMS.
func GetTeamMembers(ctx context.Context) ([]dto.TeamMember, error) {
	if !IsAvailableWithContext(ctx) {
		return nil, fmt.Errorf("content service not initialised")
	}

	ctx, cancel := context.WithTimeout(ctx, globalService.timeout)
	defer cancel()

	var members []dto.TeamMember
	err := globalService.provider.Fetch(ctx, "team-members", nil, &members)
	if err != nil {
		return nil, fmt.Errorf("fetching team members: %w", err)
	}

	return members, nil
}

// GetTeamMemberBySlug fetches a single team member by their slug.
func GetTeamMemberBySlug(ctx context.Context, slug string) (*dto.TeamMember, error) {
	if !IsAvailableWithContext(ctx) {
		return nil, fmt.Errorf("content service not initialised")
	}

	ctx, cancel := context.WithTimeout(ctx, globalService.timeout)
	defer cancel()

	var member dto.TeamMember
	err := globalService.provider.FetchOne(ctx, piko_provider.FetchOneQuery{
		CollectionName: "team-members",
		Slug:           slug,
	}, &member)
	if err != nil {
		return nil, fmt.Errorf("fetching team member %q: %w", slug, err)
	}

	return &member, nil
}

// GetServices fetches all services from the CMS.
func GetServices(ctx context.Context) ([]dto.Service, error) {
	if !IsAvailableWithContext(ctx) {
		return nil, fmt.Errorf("content service not initialised")
	}

	ctx, cancel := context.WithTimeout(ctx, globalService.timeout)
	defer cancel()

	var services []dto.Service
	err := globalService.provider.Fetch(ctx, "services", nil, &services)
	if err != nil {
		return nil, fmt.Errorf("fetching services: %w", err)
	}

	return services, nil
}

// GetServiceBySlug fetches a single service by its slug.
func GetServiceBySlug(ctx context.Context, slug string) (*dto.Service, error) {
	if !IsAvailableWithContext(ctx) {
		return nil, fmt.Errorf("content service not initialised")
	}

	ctx, cancel := context.WithTimeout(ctx, globalService.timeout)
	defer cancel()

	var service dto.Service
	err := globalService.provider.FetchOne(ctx, piko_provider.FetchOneQuery{
		CollectionName: "services",
		Slug:           slug,
	}, &service)
	if err != nil {
		return nil, fmt.Errorf("fetching service %q: %w", slug, err)
	}

	return &service, nil
}

// GetSiteText fetches the singleton site text page from the CMS.
func GetSiteText(ctx context.Context) (*dto.SiteText, error) {
	if !IsAvailableWithContext(ctx) {
		return nil, fmt.Errorf("content service not initialised")
	}

	ctx, cancel := context.WithTimeout(ctx, globalService.timeout)
	defer cancel()

	var items []dto.SiteText
	err := globalService.provider.Fetch(ctx, "site-text", nil, &items)
	if err != nil {
		return nil, fmt.Errorf("fetching site text: %w", err)
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("no site text found")
	}
	return &items[0], nil
}

// PaginatedPropertyResult holds paginated property data with metadata.
type PaginatedPropertyResult struct {
	Properties  []dto.PropertyData

	TotalItems  int

	CurrentPage int

	TotalPages  int

	PageSize    int

	HasNextPage bool

	HasPrevPage bool
}

// GetPropertiesPaginated fetches properties with server-side filtering and pagination.
// This method pushes filtering and pagination to the CMS backend for optimal performance.
func GetPropertiesPaginated(
	ctx context.Context,
	listingType string,
	queryParams url.Values,
	page int,
	pageSize int,
) (*PaginatedPropertyResult, error) {
	if !IsAvailableWithContext(ctx) {
		return nil, fmt.Errorf("content service not initialised")
	}

	ctx, cancel := context.WithTimeout(ctx, globalService.timeout)
	defer cancel()

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	filterGroup := buildPropertyFilterGroup(queryParams, listingType)

	sortField := "property_price"
	sortOrder := collection.SortAsc
	if sf := queryParams.Get("_sort"); sf != "" {
		sortField = sf
	}
	if queryParams.Get("_order") == "desc" {
		sortOrder = collection.SortDesc
	}
	sortOpts := []collection.SortOption{
		{
			Field: sortField,
			Order: sortOrder,
		},
	}

	paginationOpts := &collection.PaginationOptions{
		Limit:  pageSize,
		Offset: (page - 1) * pageSize,
	}

	fetchOpts := &collection.FetchOptions{
		FilterGroup: filterGroup,
		Pagination:  paginationOpts,
		Sort:        sortOpts,
		Projection:  PropertyListingProjection,
	}

	var properties []dto.PropertyData
	paginatedResult, err := globalService.provider.FetchWithPagination(ctx, "properties", fetchOpts, &properties)
	if err != nil {
		return nil, fmt.Errorf("fetching paginated properties: %w", err)
	}

	totalItems := paginatedResult.TotalCount
	totalPages := int(math.Ceil(float64(totalItems) / float64(pageSize)))

	return &PaginatedPropertyResult{
		Properties:  properties,
		TotalItems:  totalItems,
		CurrentPage: page,
		TotalPages:  totalPages,
		PageSize:    pageSize,
		HasNextPage: page < totalPages,
		HasPrevPage: page > 1,
	}, nil
}

// buildPropertyFilterGroup converts query parameters into a FilterGroup for CMS-side filtering.
func buildPropertyFilterGroup(queryParams url.Values, listingType string) *collection.FilterGroup {

	filters := make([]collection.Filter, 0, 10)
	filters = append(filters,
		collection.Filter{
			Field:    "listing_type",
			Operator: collection.FilterOpEquals,
			Value:    listingType,
		},
		collection.Filter{
			Field:    "show_in_listings",
			Operator: collection.FilterOpEquals,
			Value:    true,
		},
	)

	if parish := queryParams.Get("parish"); parish != "" {
		filters = append(filters, collection.Filter{
			Field:    "parish",
			Operator: collection.FilterOpEquals,
			Value:    parish,
		})
	}

	if priceMin := parsePrice(queryParams.Get("price_min")); priceMin > 0 {
		filters = append(filters, collection.Filter{
			Field:    "property_price",
			Operator: collection.FilterOpGreaterEqual,
			Value:    priceMin,
		})
	}
	if priceMax := parsePrice(queryParams.Get("price_max")); priceMax > 0 {
		filters = append(filters, collection.Filter{
			Field:    "property_price",
			Operator: collection.FilterOpLessEqual,
			Value:    priceMax,
		})
	}

	if bedrooms := parseInt(queryParams.Get("bedrooms")); bedrooms > 0 {
		filters = append(filters, collection.Filter{
			Field:    "room_setup.bedrooms",
			Operator: collection.FilterOpGreaterEqual,
			Value:    bedrooms,
		})
	}

	if bathrooms := parseInt(queryParams.Get("bathrooms")); bathrooms > 0 {
		filters = append(filters, collection.Filter{
			Field:    "room_setup.bathrooms",
			Operator: collection.FilterOpGreaterEqual,
			Value:    bathrooms,
		})
	}

	if parking := parseInt(queryParams.Get("parking")); parking > 0 {
		filters = append(filters, collection.Filter{
			Field:    "room_setup.parking",
			Operator: collection.FilterOpGreaterEqual,
			Value:    parking,
		})
	}

	if availability := queryParams.Get("availability"); availability != "" {
		if idx := strings.IndexByte(availability, ','); idx == -1 {

			filters = append(filters, collection.Filter{
				Field:    "property_status",
				Operator: collection.FilterOpEquals,
				Value:    strings.TrimSpace(availability),
			})
		} else {

			count := strings.Count(availability, ",") + 1
			cleanStatuses := make([]string, 0, count)
			start := 0
			for i := 0; i <= len(availability); i++ {
				if i == len(availability) || availability[i] == ',' {
					if trimmed := strings.TrimSpace(availability[start:i]); trimmed != "" {
						cleanStatuses = append(cleanStatuses, trimmed)
					}
					start = i + 1
				}
			}
			if len(cleanStatuses) > 0 {
				filters = append(filters, collection.Filter{
					Field:    "property_status",
					Operator: collection.FilterOpIn,
					Value:    cleanStatuses,
				})
			}
		}
	}

	if features := queryParams.Get("features"); features != "" {
		featureList := strings.Split(features, ",")
		for _, feature := range featureList {
			if trimmed := strings.TrimSpace(feature); trimmed != "" {
				filters = append(filters, collection.Filter{
					Field:    "property_overview",
					Operator: collection.FilterOpContains,
					Value:    trimmed,
				})
			}
		}
	}

	return &collection.FilterGroup{
		Logic:   "AND",
		Filters: filters,
	}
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

// parseInt converts a string to an integer, returning 0 if invalid.
func parseInt(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}

	if val, err := strconv.Atoi(s); err == nil {
		return val
	}

	return 0
}

// GetSimilarProperties fetches properties similar to the given one, excluding it from results.
// It filters by listing type and optionally by price range (±50% of current price).
// Falls back to non-price-filtered results only if fewer than 3 similar properties found.
func GetSimilarProperties(
	ctx context.Context,
	excludeRefNo string,
	listingType string,
	currentPrice int,
	limit int,
) ([]dto.PropertyData, error) {
	if !IsAvailableWithContext(ctx) {
		return nil, fmt.Errorf("content service not initialised")
	}

	ctx, cancel := context.WithTimeout(ctx, globalService.timeout)
	defer cancel()

	if limit < 1 {
		limit = 6
	}

	const minResultsBeforeFallback = 3

	filters := make([]collection.Filter, 0, 5)
	filters = append(filters,
		collection.Filter{
			Field:    "listing_type",
			Operator: collection.FilterOpEquals,
			Value:    listingType,
		},
		collection.Filter{
			Field:    "show_in_listings",
			Operator: collection.FilterOpEquals,
			Value:    true,
		},
		collection.Filter{
			Field:    "property_ref_no",
			Operator: collection.FilterOpNotEquals,
			Value:    excludeRefNo,
		},
	)

	if currentPrice > 0 {
		priceMin := int(float64(currentPrice) * 0.50)
		priceMax := int(float64(currentPrice) * 1.50)
		filters = append(filters,
			collection.Filter{
				Field:    "property_price",
				Operator: collection.FilterOpGreaterEqual,
				Value:    priceMin,
			},
			collection.Filter{
				Field:    "property_price",
				Operator: collection.FilterOpLessEqual,
				Value:    priceMax,
			},
		)
	}

	fetchOpts := &collection.FetchOptions{
		FilterGroup: &collection.FilterGroup{
			Logic:   "AND",
			Filters: filters,
		},
		Pagination: &collection.PaginationOptions{
			Limit:  limit,
			Offset: 0,
		},
		Sort: []collection.SortOption{
			{
				Order: collection.SortRandom,
			},
		},
		Projection: PropertyListingProjection,
	}

	var properties []dto.PropertyData
	_, err := globalService.provider.FetchWithPagination(ctx, "properties", fetchOpts, &properties)
	if err != nil {
		return nil, fmt.Errorf("fetching similar properties: %w", err)
	}

	if len(properties) < minResultsBeforeFallback && currentPrice > 0 {

		filtersWithoutPrice := make([]collection.Filter, 0, 3+len(properties))
		filtersWithoutPrice = append(filtersWithoutPrice,
			collection.Filter{
				Field:    "listing_type",
				Operator: collection.FilterOpEquals,
				Value:    listingType,
			},
			collection.Filter{
				Field:    "show_in_listings",
				Operator: collection.FilterOpEquals,
				Value:    true,
			},
			collection.Filter{
				Field:    "property_ref_no",
				Operator: collection.FilterOpNotEquals,
				Value:    excludeRefNo,
			},
		)

		for _, p := range properties {
			filtersWithoutPrice = append(filtersWithoutPrice, collection.Filter{
				Field:    "property_ref_no",
				Operator: collection.FilterOpNotEquals,
				Value:    p.PropertyRefNo.String(),
			})
		}

		fetchOpts.FilterGroup.Filters = filtersWithoutPrice
		fetchOpts.Pagination.Limit = limit - len(properties)

		var moreProperties []dto.PropertyData
		_, err := globalService.provider.FetchWithPagination(ctx, "properties", fetchOpts, &moreProperties)
		if err == nil {
			properties = append(properties, moreProperties...)
		}
	}

	return properties, nil
}

// Ensure json is used (required for filter value encoding)
var _ = json.Marshal
