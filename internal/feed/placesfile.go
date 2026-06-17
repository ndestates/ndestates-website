package feed

import (
	"encoding/xml"
	"regexp"
	"strconv"
	"strings"
	"time"

	"nd-estates-website/internal/domain"
	"nd-estates-website/internal/dto"
	"nd-estates-website/internal/seo"
)

// PlacesFile is the root XML element wrapping all properties.
type PlacesFile struct {
	XMLName    xml.Name       `xml:"xml"`

	Properties []FeedProperty `xml:"property"`
}

// FeedProperty represents a single property in the XML feed.
type FeedProperty struct {
	URL           string          `xml:"url"`

	PropertyName  string          `xml:"propertyname"`

	PropertyType  string          `xml:"propertytype"`

	Price         int             `xml:"price"`

	Parish        string          `xml:"parish"`

	Reference     string          `xml:"reference"`

	Status        string          `xml:"status"`

	Type          string          `xml:"type"`

	Tenure        string          `xml:"tenure"`

	Qualification string          `xml:"qualification"`

	Bedrooms      int             `xml:"bedrooms"`

	Bathrooms     int             `xml:"bathrooms"`

	Receptions    int             `xml:"receptions"`

	StreetName    string          `xml:"streetname"`

	Parking       int             `xml:"parking"`

	Latitude      string          `xml:"latitude"`

	Longitude     string          `xml:"longitude"`

	Description   string          `xml:"description"`

	ImageOne      string          `xml:"image_one"`

	ImageTwo      string          `xml:"image_two"`

	ImageThree    string          `xml:"image_three"`

	ImageFour     string          `xml:"image_four"`

	ImageFive     string          `xml:"image_five"`

	Images        FeedImages      `xml:"images"`

	OpenViewing   FeedOpenViewing `xml:"openViewing"`

	Agent         FeedAgent       `xml:"agent"`
}

// FeedImages wraps the list of all property image URLs.
type FeedImages struct {
	Images []string `xml:"image"`
}

// FeedOpenViewing represents open viewing schedule info.
type FeedOpenViewing struct {
	From            string     `xml:"from,omitempty"`

	To              string     `xml:"to,omitempty"`

	AppointmentOnly int        `xml:"appointmentOnly"`

	Agent           *FeedAgent `xml:"agent,omitempty"`
}

// FeedAgent represents the agent/contact for a property or viewing.
type FeedAgent struct {
	Name         string `xml:"name"`

	Email        string `xml:"email,omitempty"`

	OfficeNumber string `xml:"officeNumber,omitempty"`
}

// Feed-specific value maps. These map from the DTO enum string values
// to the values expected in the XML feed format.
var tenureFeedMap = map[string]string{
	"freehold":        "freehold",
	"share-transfer":  "shareTransfer",
	"flying-freehold": "flyingFreehold",
}

var qualificationFeedMap = map[string]string{
	"qual-only": "qualified",
	"no-qual":   "",
}

const (
	defaultAgentName   = "ND Estates"

	defaultOfficePhone = "01534730867"
)

// BuildPlacesFile generates the placesfile.xml content from property data.
func BuildPlacesFile(properties []dto.PropertyData) ([]byte, error) {
	feed := PlacesFile{
		Properties: make([]FeedProperty, 0, len(properties)),
	}

	for _, p := range properties {
		if !p.IsVisibleInListings() {
			continue
		}
		if p.PropertyStatus.String() != "available" {
			continue
		}
		if p.HideFromFeed.Bool() {
			continue
		}
		fp := buildFeedProperty(p)
		feed.Properties = append(feed.Properties, fp)
	}

	output, err := xml.MarshalIndent(feed, "", "    ")
	if err != nil {
		return nil, err
	}

	header := []byte(xml.Header)
	return append(header, output...), nil
}

func buildFeedProperty(p dto.PropertyData) FeedProperty {
	fp := FeedProperty{
		URL:           seo.BuildCanonicalURL("/properties/" + p.Slug.String()),
		PropertyName:  p.Title.String(),
		PropertyType:  p.PropertyType.Value.DisplayName(),
		Price:         p.PropertyPrice.Int(),
		Parish:        domain.GetParish(p.Parish.String()),
		Reference:     p.PropertyRefNo.String(),
		Status:        domain.GetListingStatus(p.PropertyStatus.String()),
		Type:          mapListingType(p.ListingType.String()),
		Tenure:        mapTenure(p.Tenure.String()),
		Qualification: mapQualification(p.Qualifications.String()),
		Bedrooms:      p.RoomSetupBedroomsInt(),
		Bathrooms:     p.RoomSetupBathroomsInt(),
		Receptions:    p.RoomSetupReceptionsInt(),
		StreetName:    p.Address.String(),
		Parking:       p.RoomSetupParkingInt(),
		Description:   buildDescription(p),
	}

	fp.Latitude, fp.Longitude = propertyCoordinates(p)

	setPropertyImages(&fp, p)

	fp.Agent = propertyAgent(p)
	if p.HasUpcomingOpenViewing() {
		fp.OpenViewing = buildOpenViewing(p)
	} else {
		fp.OpenViewing = FeedOpenViewing{AppointmentOnly: 0}
	}

	return fp
}

func mapListingType(lt string) string {
	if lt == "sale" {
		return "buy"
	}
	return "rent"
}

func mapTenure(t string) string {
	if v, ok := tenureFeedMap[t]; ok {
		return v
	}
	return t
}

func mapQualification(q string) string {
	if v, ok := qualificationFeedMap[q]; ok {
		return v
	}
	return q
}

func buildDescription(p dto.PropertyData) string {
	paragraphs := p.PropertyOverview.Strings()
	if len(paragraphs) == 0 {
		return ""
	}
	joined := strings.Join(paragraphs, " ")
	result := seo.StripHTML(joined)
	result = strings.ReplaceAll(result, "\n", " ")
	result = strings.ReplaceAll(result, "\r", " ")
	return result
}

// propertyCoordinates returns the property's latitude and longitude. The
// dedicated lat/lng fields are authoritative — MapLocationURL is auto-derived
// from them and only consulted as a fallback if an agent has cleared the
// numeric fields but kept a map URL.
func propertyCoordinates(p dto.PropertyData) (lat, lng string) {
	lat = strings.TrimSpace(p.Latitude.String())
	lng = strings.TrimSpace(p.Longitude.String())
	if lat != "" && lng != "" {
		return lat, lng
	}
	return extractCoordinatesFromURL(p.MapLocationURL.String())
}

var coordPairRE = regexp.MustCompile(`(-?\d+\.\d+)\s*,\s*(-?\d+\.\d+)`)

func extractCoordinatesFromURL(mapURL string) (lat, lng string) {
	if mapURL == "" {
		return "", ""
	}
	if m := coordPairRE.FindStringSubmatch(mapURL); m != nil {
		return m[1], m[2]
	}
	return "", ""
}

func setPropertyImages(fp *FeedProperty, p dto.PropertyData) {
	imageURLs := make([]string, 0, len(p.Images))
	for _, img := range p.Images {
		if img.URL != "" {
			imageURLs = append(imageURLs, img.URL)
		}
	}

	if len(imageURLs) > 0 {
		fp.ImageOne = imageURLs[0]
	}
	if len(imageURLs) > 1 {
		fp.ImageTwo = imageURLs[1]
	}
	if len(imageURLs) > 2 {
		fp.ImageThree = imageURLs[2]
	}
	if len(imageURLs) > 3 {
		fp.ImageFour = imageURLs[3]
	}
	if len(imageURLs) > 4 {
		fp.ImageFive = imageURLs[4]
	}

	fp.Images = FeedImages{Images: imageURLs}
}

func buildOpenViewing(p dto.PropertyData) FeedOpenViewing {
	from, to := openViewingWindow(p.OpenViewing.Data.Date.Time(), p.OpenViewing.Data.Time.String())

	ov := FeedOpenViewing{
		From:            from.Format(time.RFC3339),
		To:              to.Format(time.RFC3339),
		AppointmentOnly: 0,
	}

	if p.OpenViewingHasAgent() {
		agent := p.OpenViewingGetAgent()
		a := FeedAgent{
			Name:         agent.FullName(),
			Email:        agent.EmailString(),
			OfficeNumber: defaultOfficePhone,
		}
		ov.Agent = &a
	} else {
		a := defaultAgent()
		ov.Agent = &a
	}

	return ov
}

func defaultAgent() FeedAgent {
	return FeedAgent{
		Name:         defaultAgentName,
		OfficeNumber: defaultOfficePhone,
	}
}

// propertyAgent resolves the property-level agent for the feed. An upcoming
// open viewing with an assigned viewing agent wins — that's the person the
// prospect will actually meet. Otherwise the property's assigned listing
// agent is used, falling back to the company name when neither is set.
func propertyAgent(p dto.PropertyData) FeedAgent {
	if p.HasUpcomingOpenViewing() && p.OpenViewingHasAgent() {
		return feedAgentFromTeamMember(p.OpenViewingGetAgent())
	}
	if p.HasListingAgent() {
		return feedAgentFromTeamMember(p.GetListingAgent())
	}
	return defaultAgent()
}

func feedAgentFromTeamMember(t dto.TeamMember) FeedAgent {
	return FeedAgent{
		Name:         t.FullName(),
		Email:        t.EmailString(),
		OfficeNumber: defaultOfficePhone,
	}
}

const defaultViewingDuration = 30 * time.Minute

// timeRangeRE matches a single HH:MM time or a HH:MM-HH:MM range, with
// optional am/pm markers. It is intentionally lax so agent-entered strings
// like "10:30", "10am", "10:00 - 11:30", or "2pm to 3pm" all parse.
var timeRangeRE = regexp.MustCompile(`(?i)(\d{1,2})(?::(\d{2}))?\s*(am|pm)?(?:\s*[-–to]+\s*(\d{1,2})(?::(\d{2}))?\s*(am|pm)?)?`)

// openViewingWindow returns the from/to instants of a viewing, combining the
// date with the optional free-text time field. If the time can't be parsed,
// the window falls back to the date at midnight + defaultViewingDuration.
func openViewingWindow(date time.Time, timeStr string) (from, to time.Time) {
	from = date
	to = date.Add(defaultViewingDuration)

	timeStr = strings.TrimSpace(timeStr)
	if timeStr == "" {
		return from, to
	}

	m := timeRangeRE.FindStringSubmatch(timeStr)
	if m == nil {
		return from, to
	}

	startHour, startMin, ok := parseClock(m[1], m[2], m[3])
	if !ok {
		return from, to
	}
	from = time.Date(date.Year(), date.Month(), date.Day(), startHour, startMin, 0, 0, date.Location())

	if m[4] != "" {

		endMarker := m[6]
		if endMarker == "" {
			endMarker = m[3]
		}
		endHour, endMin, endOK := parseClock(m[4], m[5], endMarker)
		if endOK {
			to = time.Date(date.Year(), date.Month(), date.Day(), endHour, endMin, 0, 0, date.Location())
			if !to.After(from) {
				to = from.Add(defaultViewingDuration)
			}
			return from, to
		}
	}

	to = from.Add(defaultViewingDuration)
	return from, to
}

func parseClock(hourStr, minStr, marker string) (hour, minute int, ok bool) {
	h, err := strconv.Atoi(hourStr)
	if err != nil || h < 0 || h > 23 {
		return 0, 0, false
	}
	m := 0
	if minStr != "" {
		mm, err := strconv.Atoi(minStr)
		if err != nil || mm < 0 || mm > 59 {
			return 0, 0, false
		}
		m = mm
	}
	switch strings.ToLower(marker) {
	case "am":
		if h == 12 {
			h = 0
		}
	case "pm":
		if h < 12 {
			h += 12
		}
	}
	return h, m, true
}
