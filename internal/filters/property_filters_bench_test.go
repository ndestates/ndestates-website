package filters

import (
	"net/url"
	"testing"
)

func BenchmarkParsePropertyFilters(b *testing.B) {
	params := url.Values{
		"parish":       []string{"st-helier"},
		"availability": []string{"available,under-offer"},
		"price_min":    []string{"200k"},
		"price_max":    []string{"1m"},
		"bedrooms":     []string{"2"},
		"bathrooms":    []string{"1"},
		"features":     []string{"garden,parking"},
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = ParsePropertyFilters(params)
	}
}

func BenchmarkParsePropertyFiltersPooled(b *testing.B) {
	params := url.Values{
		"parish":       []string{"st-helier"},
		"availability": []string{"available,under-offer"},
		"price_min":    []string{"200k"},
		"price_max":    []string{"1m"},
		"bedrooms":     []string{"2"},
		"bathrooms":    []string{"1"},
		"features":     []string{"garden,parking"},
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		f := ParsePropertyFiltersPooled(params)
		PutPropertyFilters(f)
	}
}

func BenchmarkParseMultiValue_Single(b *testing.B) {
	s := "available"
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = parseMultiValue(s)
	}
}

func BenchmarkParseMultiValue_Multiple(b *testing.B) {
	s := "available,under-offer,sold-by-nde"
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = parseMultiValue(s)
	}
}

func BenchmarkParsePrice_WithSuffix(b *testing.B) {
	b.Run("k_suffix", func(b *testing.B) {
		s := "200k"
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = parsePrice(s)
		}
	})

	b.Run("m_suffix", func(b *testing.B) {
		s := "1.5m"
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = parsePrice(s)
		}
	})

	b.Run("plain_int", func(b *testing.B) {
		s := "500000"
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = parsePrice(s)
		}
	})
}
