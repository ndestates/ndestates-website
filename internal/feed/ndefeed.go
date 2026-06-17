package feed

import (
	"encoding/xml"

	"nd-estates-website/internal/domain"
	"nd-estates-website/internal/dto"
	"nd-estates-website/internal/seo"
)

// NDEFeedFile is the root XML element for the NDE feed.
type NDEFeedFile struct {
	XMLName    xml.Name          `xml:"xml"`

	Properties []NDEFeedProperty `xml:"property"`
}

// NDEFeedProperty represents a single property in the NDE XML feed.
type NDEFeedProperty struct {
	URL            string          `xml:"url"`

	PropertyName   string          `xml:"propertyname"`

	HouseName      string          `xml:"houseName"`

	PropertyType   string          `xml:"propertytype"`

	Price          int             `xml:"price"`

	PriceType      string          `xml:"priceType"`

	Parish         string          `xml:"parish"`

	Reference      string          `xml:"reference"`

	Status         string          `xml:"status"`

	Type           string          `xml:"type"`

	Tenure         string          `xml:"tenure"`

	Qualification  string          `xml:"qualification"`

	Bedrooms       int             `xml:"bedrooms"`

	Bathrooms      int             `xml:"bathrooms"`

	Receptions     int             `xml:"receptions"`

	StreetName     string          `xml:"streetname"`

	Parking        int             `xml:"parking"`

	What3Words     string          `xml:"what3words"`

	Latitude       string          `xml:"latitude"`

	Longitude      string          `xml:"longitude"`

	VirtualTourURL string          `xml:"virtualTourUrl"`

	Description    string          `xml:"description"`

	ImageOne       string          `xml:"image_one"`

	ImageTwo       string          `xml:"image_two"`

	ImageThree     string          `xml:"image_three"`

	ImageFour      string          `xml:"image_four"`

	ImageFive      string          `xml:"image_five"`

	Images         FeedImages      `xml:"images"`

	OpenViewing    FeedOpenViewing `xml:"openViewing"`

	Agent          FeedAgent       `xml:"agent"`
}

// BuildNDEFeed generates the ndefeed.xml content from property data.
func BuildNDEFeed(properties []dto.PropertyData) ([]byte, error) {
	feed := NDEFeedFile{
		Properties: make([]NDEFeedProperty, 0, len(properties)),
	}

	for _, p := range properties {
		if !p.IsVisibleInListings() {
			continue
		}
		if p.HideFromFeed.Bool() {
			continue
		}
		fp := buildNDEFeedProperty(p)
		feed.Properties = append(feed.Properties, fp)
	}

	output, err := xml.MarshalIndent(feed, "", "    ")
	if err != nil {
		return nil, err
	}

	header := []byte(xml.Header)
	return append(header, output...), nil
}

func buildNDEFeedProperty(p dto.PropertyData) NDEFeedProperty {
	fp := NDEFeedProperty{
		URL:            seo.BuildCanonicalURL("/properties/" + p.Slug.String()),
		PropertyName:   p.Title.String(),
		HouseName:      p.Address.String(),
		PropertyType:   p.PropertyType.Value.DisplayName(),
		Price:          p.PropertyPrice.Int(),
		PriceType:      "Asking",
		Parish:         domain.GetParish(p.Parish.String()),
		Reference:      p.PropertyRefNo.String(),
		Status:         domain.GetListingStatus(p.PropertyStatus.String()),
		Type:           mapListingType(p.ListingType.String()),
		Tenure:         mapTenure(p.Tenure.String()),
		Qualification:  mapQualification(p.Qualifications.String()),
		Bedrooms:       p.RoomSetupBedroomsInt(),
		Bathrooms:      p.RoomSetupBathroomsInt(),
		Receptions:     p.RoomSetupReceptionsInt(),
		StreetName:     p.Address.String(),
		Parking:        p.RoomSetupParkingInt(),
		What3Words:     p.WhatThreeWords.String(),
		VirtualTourURL: p.VirtualTourURL.String(),
		Description:    buildDescription(p),
	}

	fp.Latitude, fp.Longitude = propertyCoordinates(p)

	setNDEPropertyImages(&fp, p)

	fp.Agent = propertyAgent(p)
	if p.HasUpcomingOpenViewing() {
		fp.OpenViewing = buildOpenViewing(p)
	} else {
		fp.OpenViewing = FeedOpenViewing{AppointmentOnly: 0}
	}

	return fp
}

func setNDEPropertyImages(fp *NDEFeedProperty, p dto.PropertyData) {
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
