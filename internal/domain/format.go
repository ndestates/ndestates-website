package domain

import (
	"context"
	"strconv"
	"strings"
	"time"

	markdown "piko.sh/piko/wdk/markdown/markdown_provider_goldmark"
)

var ParishMap = map[string]string{
	"st-helier":   "St Helier",
	"st-peter":    "St Peter",
	"st-clement":  "St Clement",
	"st-brelade":  "St Brelade",
	"st-ouen":     "St Ouen",
	"grouville":   "Grouville",
	"trinity":     "Trinity",
	"st-mary":     "St Mary",
	"st-lawrence": "St Lawrence",
	"st-martin":   "St Martin",
	"st-saviour":  "St Saviour",
	"st-john":     "St John",
}

var ListingStatusMap = map[string]string{
	"available":            "Available",
	"under-offer":          "Under offer",
	"under-offer-with-nde": "Under offer with ND Estates",
	"let":                  "Let",
	"let-by-nde":           "Let by ND Estates",
	"sold":                 "Sold",
	"sold-by-nde":          "Sold by ND Estates",
}

var QualificationsMap = map[string]string{
	"no-qual":   "Non-qualified",
	"qual-only": "Qualified only",
}

func GetParish(parish string) string {
	return ParishMap[parish]
}

func GetListingStatus(listingStatus string) string {
	return ListingStatusMap[listingStatus]
}

func GetListingStatusColour(listingStatus string) string {
	switch listingStatus {
	case "available":
		return "secondary"
	case "under-offer", "under-offer-with-nde":
		return "primary"
	case "let", "let-by-nde", "sold", "sold-by-nde":
		return "prim-dark"
	}
	return "secondary"
}

func GetQualifications(qualifications string) string {
	return QualificationsMap[qualifications]
}

var LeaseTermMap = map[string]string{
	"not-applicable": "Not Applicable",
	"6-months":       "6 Months",
	"9-months":       "9 Months",
	"1-year":         "1 Year",
	"2-years":        "2 Years",
	"3-years":        "3 Years",
}

func GetLeaseTerm(leaseTerm string) string {
	return LeaseTermMap[leaseTerm]
}

var ListingTypeMap = map[string]string{
	"rent": "Rent",
	"sale": "Sale",
}

func GetListingType(listingType string) string {
	return ListingTypeMap[listingType]
}

var PriceTypeMap = map[string]string{
	"asking":                     "Asking",
	"offers-over":                "Offers Over",
	"fixed":                      "Fixed",
	"poa":                        "POA",
	"sale-by-tender":             "Sale by Tender",
	"guide-price":                "Guide Price",
	"andium-scheme-asking-price": "Andium Scheme Asking Price",
}

func GetPriceType(priceType string) string {
	return PriceTypeMap[priceType]
}

var PropertyStyleMap = map[string]string{
	"detached":                   "Detached",
	"semi-detached":              "Semi-Detached",
	"terraced":                   "Terraced",
	"garage-linked":              "Garage-Linked",
	"end-terraced":               "End Terraced",
	"bungalow":                   "Bungalow",
	"flatted-dwelling":           "Flatted Dwelling",
	"loft-style":                 "Loft Style",
	"secure-under-cover-parking": "Secure Under Cover Parking",
	"open-parking":               "Open Parking",
}

func GetPropertyStyle(propertyStyle string) string {
	return PropertyStyleMap[propertyStyle]
}

var TenureMap = map[string]string{
	"not-applicable":  "Not Applicable",
	"freehold":        "Freehold",
	"share-transfer":  "Share Transfer",
	"flying-freehold": "Flying Freehold",
}

func GetTenure(tenure string) string {
	return TenureMap[tenure]
}

var PetPolicyMap = map[string]string{
	"allowed":        "Allowed",
	"not-allowed":    "Not allowed",
	"not-applicable": "Not Applicable",
	"negotiable":     "Negotiable",
}

func GetPetPolicy(petPolicy string) string {
	return PetPolicyMap[petPolicy]
}

// FormatNumber formats an integer with English-style comma separators (e.g., 1,234,567).
// This is a fast implementation that avoids the overhead of golang.org/x/text/message.
func FormatNumber(n int) string {
	if n == 0 {
		return "0"
	}

	negative := n < 0
	if negative {
		n = -n
	}

	s := strconv.Itoa(n)
	slen := len(s)

	commas := (slen - 1) / 3
	if commas == 0 {
		if negative {
			return "-" + s
		}
		return s
	}

	resultLen := slen + commas
	if negative {
		resultLen++
	}

	result := make([]byte, resultLen)
	resultIdx := resultLen - 1
	for i := slen - 1; i >= 0; i-- {
		result[resultIdx] = s[i]
		resultIdx--

		if (slen-i)%3 == 0 && i > 0 {
			result[resultIdx] = ','
			resultIdx--
		}
	}

	if negative {
		result[0] = '-'
	}

	return string(result)
}

// FormatDate formats a time.Time as a UK date string (e.g., "24 Aug 2024").
func FormatDate(t time.Time) string {
	return t.Format("2 Jan 2006")
}

// FormatDateWithTime formats a time.Time as a UK date string with time (e.g., "10:00 24 Aug 2024").
func FormatDateWithTime(t time.Time) string {
	return t.Format("15:04 2 Jan 2006")
}

// ExtractWhat3Words extracts the three words from a what3words URL
// and returns them in standard ///word.word.word notation.
// Handles both full URLs (https://w3w.co/word.word.word) and bare words.
func ExtractWhat3Words(urlStr string) string {
	const prefix = "https://w3w.co/"
	if strings.HasPrefix(urlStr, prefix) {
		return "///" + urlStr[len(prefix):]
	}
	if urlStr != "" && !strings.Contains(urlStr, "/") {
		return "///" + urlStr
	}
	return urlStr
}

// MarkdownToHTML converts a markdown string to HTML.
// Uses Piko's markdown parser with safe mode (raw HTML is omitted).
func MarkdownToHTML(md string) string {
	return markdown.ToHTML(context.Background(), md)
}

// MarkdownFirstParagraphHTML converts markdown to HTML and returns only the
// content of the first <p> tag (without the wrapping <p></p> tags).
func MarkdownFirstParagraphHTML(md string) string {
	html := markdown.ToHTML(context.Background(), md)
	start := strings.Index(html, "<p>")
	if start == -1 {
		return html
	}
	end := strings.Index(html, "</p>")
	if end == -1 {
		return html
	}
	return html[start+3 : end]
}
