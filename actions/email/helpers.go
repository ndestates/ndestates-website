package email

import (
	"context"
	"nd-estates-website/internal/database"
	"nd-estates-website/internal/dto"
	"nd-estates-website/internal/env"
	"nd-estates-website/internal/mailchimp"
	"time"

	"piko.sh/piko/wdk/email"
)

// sendContactInternalEmail sends a notification email to ND Estates staff about a new contact form submission.
// Contact form submissions go to both sales and lettings.
func sendContactInternalEmail(ctx context.Context, props dto.ContactInternalEmailProps) error {
	builder, err := email.NewTemplatedEmailBuilderFromDefault[dto.ContactInternalEmailProps]()
	if err != nil {
		return err
	}
	cfg := env.Get()
	return builder.
		To(cfg.NDEstatesSalesEmail, cfg.NDEstatesLettingsEmail).
		Subject("New Contact Form Submission - " + props.FirstName + " " + props.LastName).
		BodyTemplate("emails/contact_internal.pk").
		Props(props).
		Do(ctx)
}

// sendValuationInternalEmail sends a notification email to ND Estates staff about a new valuation request.
// Routes to sales for sale valuations, lettings for lettings valuations, or both for combined.
func sendValuationInternalEmail(ctx context.Context, props dto.ValuationInternalEmailProps, valuationType string) error {
	builder, err := email.NewTemplatedEmailBuilderFromDefault[dto.ValuationInternalEmailProps]()
	if err != nil {
		return err
	}
	cfg := env.Get()
	recipients := valuationRecipients(cfg, valuationType)
	return builder.
		To(recipients...).
		Subject("New Valuation Request - " + props.ValuationType + " - " + props.FirstName + " " + props.LastName).
		BodyTemplate("emails/valuation_internal.pk").
		Props(props).
		Do(ctx)
}

// sendBookViewingInternalEmail sends a notification email to ND Estates staff about a new viewing request.
// Routes to sales if the property is for sale, lettings if for rent, or both if unknown.
func sendBookViewingInternalEmail(ctx context.Context, props dto.BookViewingInternalEmailProps, listingType string) error {
	builder, err := email.NewTemplatedEmailBuilderFromDefault[dto.BookViewingInternalEmailProps]()
	if err != nil {
		return err
	}
	subject := "New Viewing Request - " + props.FirstName + " " + props.LastName
	if props.PropertyRef != "" {
		subject = "New Viewing Request - " + props.PropertyRef + " - " + props.FirstName + " " + props.LastName
	}
	cfg := env.Get()
	var recipients []string
	switch listingType {
	case "sale":
		recipients = []string{cfg.NDEstatesSalesEmail}
	case "rent":
		recipients = []string{cfg.NDEstatesLettingsEmail}
	default:
		recipients = []string{cfg.NDEstatesSalesEmail, cfg.NDEstatesLettingsEmail}
	}
	return builder.
		To(recipients...).
		Subject(subject).
		BodyTemplate("emails/book_viewing_internal.pk").
		Props(props).
		Do(ctx)
}

// containsConsent checks if a specific consent value exists in the consent array.
func containsConsent(consents []string, consent string) bool {
	for _, c := range consents {
		if c == consent {
			return true
		}
	}
	return false
}

// consentValue returns "Yes" if the consent key is present, "No" otherwise.
func consentValue(consents []string, key string) string {
	if containsConsent(consents, key) {
		return "Yes"
	}
	return "No"
}

// formatConsentData formats the consent preferences into a human-readable string.
func formatConsentData(consents []string) string {
	if len(consents) == 0 {
		return "No communication preferences selected"
	}

	var formatted string
	for _, consent := range consents {
		switch consent {
		case "consent-emails":
			if formatted != "" {
				formatted += ", "
			}
			formatted += "Email communications"
		case "consent-phone-calls":
			if formatted != "" {
				formatted += ", "
			}
			formatted += "Phone calls"
		case "consent-sms":
			if formatted != "" {
				formatted += ", "
			}
			formatted += "SMS messages"
		default:
			if formatted != "" {
				formatted += ", "
			}
			formatted += consent
		}
	}
	return formatted
}

// formatNameTitle converts the name title value to a display-friendly format.
func formatNameTitle(title string) string {
	switch title {
	case "mr":
		return "Mr"
	case "mrs":
		return "Mrs"
	case "miss":
		return "Miss"
	case "ms":
		return "Ms"
	case "dr":
		return "Dr"
	case "sir":
		return "Sir"
	default:
		return ""
	}
}

// formatValuationType converts the valuation type value to a display-friendly format.
func formatValuationType(valType string) string {
	switch valType {
	case "sale":
		return "Sale"
	case "lettings":
		return "Letting Only"
	case "sale-rental":
		return "Lettings & Management"
	default:
		return valType
	}
}

// formatRoomCount formats the room count, returning "Not specified" if empty.
func formatRoomCount(count string) string {
	if count == "" || count == "0" {
		return "Not specified"
	}
	return count
}

// baseMergeFields returns the merge fields common to all form submissions.
func baseMergeFields(firstName, lastName, nameTitle, phone string, consents []string) map[string]string {
	now := time.Now().Format("01/02/2006")
	return map[string]string{
		mailchimp.MergeFieldFName:        firstName,
		mailchimp.MergeFieldLName:        lastName,
		mailchimp.MergeFieldFullName:     firstName + " " + lastName,
		mailchimp.MergeFieldTitle:        formatNameTitle(nameTitle),
		mailchimp.MergeFieldSalutation:   formatNameTitle(nameTitle),
		mailchimp.MergeFieldTelephone:    phone,
		mailchimp.MergeFieldEmailConsent: consentValue(consents, "consent-emails"),
		mailchimp.MergeFieldSMSConsent:   consentValue(consents, "consent-sms"),
		mailchimp.MergeFieldTelConsent:   consentValue(consents, "consent-phone-calls"),
		mailchimp.MergeFieldTandCs:       "Yes",
		mailchimp.MergeFieldPrivacy:      "Yes",
		mailchimp.MergeFieldCreateDate:   now,
		mailchimp.MergeFieldAmendDate:    now,
		mailchimp.MergeFieldActive:       "Yes",
	}
}

// buildContactMergeFields builds the Mailchimp merge fields for a contact form submission.
func buildContactMergeFields(input ContactInput) map[string]string {
	fields := baseMergeFields(input.FirstName, input.LastName, input.NameTitle, input.Phone, input.ConsentCommunications)
	fields[mailchimp.MergeFieldSource] = "Website - Contact"
	fields[mailchimp.MergeFieldLooking] = "Not looking"
	fields[mailchimp.MergeFieldMessage] = input.Message
	return fields
}

// buildValuationMergeFields builds the Mailchimp merge fields for a valuation form submission.
func buildValuationMergeFields(input ValuationInput) map[string]string {
	fields := baseMergeFields(input.FirstName, input.LastName, input.NameTitle, input.Phone, input.ConsentCommunications)
	fields[mailchimp.MergeFieldSource] = "Website - Valuation"
	fields[mailchimp.MergeFieldMessage] = input.Notes
	fields[mailchimp.MergeFieldBaths] = input.Bathrooms
	fields[mailchimp.MergeFieldTotalBeds] = input.Bedrooms
	if input.Address != "" {
		fields[mailchimp.MergeFieldArea] = input.Address
	}

	switch input.ValuationType {
	case "sale":
		fields[mailchimp.MergeFieldLooking] = "Selling"
	case "lettings":
		fields[mailchimp.MergeFieldLooking] = "Rent"
	case "sale-rental":
		fields[mailchimp.MergeFieldLooking] = "Buying & Selling"
	}

	return fields
}

// resolvePropertyDetails looks up a property by reference number and returns its
// title and listing type. Returns empty strings if not found.
func resolvePropertyDetails(ctx context.Context, propertyRef string) (title string, listingType string) {
	if propertyRef == "" {
		return "", ""
	}
	for _, p := range database.GetPropertiesWithContext(ctx) {
		if p.MatchesPropertyRefNo(propertyRef) {
			return p.Title.String(), p.ListingType.String()
		}
	}
	return "", ""
}

// valuationRecipients returns the email recipients based on the valuation type.
func valuationRecipients(cfg *env.Env, valuationType string) []string {
	switch valuationType {
	case "sale":
		return []string{cfg.NDEstatesSalesEmail}
	case "lettings":
		return []string{cfg.NDEstatesLettingsEmail}
	default:
		return []string{cfg.NDEstatesSalesEmail, cfg.NDEstatesLettingsEmail}
	}
}

// buildBookViewingMergeFields builds the Mailchimp merge fields for a book viewing form submission.
func buildBookViewingMergeFields(input BookingInput, propertyTitle string, listingType string) map[string]string {
	fields := baseMergeFields(input.FirstName, input.LastName, input.NameTitle, input.Phone, input.ConsentCommunications)
	fields[mailchimp.MergeFieldSource] = "Website - Book Viewing"
	switch listingType {
	case "rent":
		fields[mailchimp.MergeFieldLooking] = "Rent"
	default:
		fields[mailchimp.MergeFieldLooking] = "Buy"
	}
	fields[mailchimp.MergeFieldMessage] = input.Message
	if input.PropertyPrice != "" {
		fields[mailchimp.MergeFieldPrice] = input.PropertyPrice
	}
	if input.PropertyRef != "" {
		fields[mailchimp.MergeFieldListingID] = input.PropertyRef
	}
	if propertyTitle != "" {
		fields[mailchimp.MergeFieldViewingProperty] = propertyTitle
	}
	if input.PreferredDatetime != "" {
		fields[mailchimp.MergeFieldViewingTimes] = input.PreferredDatetime
	}
	return fields
}
