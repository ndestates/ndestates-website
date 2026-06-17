package email

import (
	"fmt"
	"nd-estates-website/internal/dto"
	"nd-estates-website/internal/mailchimp"
	"time"

	"piko.sh/piko"
)

// BookingAction handles book viewing form submissions.
type BookingAction struct {
	piko.ActionMetadata
}

// CaptchaConfig marks this action as requiring captcha verification.
func (BookingAction) CaptchaConfig() *piko.CaptchaConfig {
	return &piko.CaptchaConfig{Provider: "turnstile"}
}

// BookingInput contains the form fields submitted by the book viewing form.
type BookingInput struct {
	PropertyRef           string   `json:"property_ref"`

	PropertyPrice         string   `json:"property_price"`

	NameTitle             string   `json:"name_title"`

	FirstName             string   `json:"firstname" validate:"required"`

	LastName              string   `json:"lastname" validate:"required"`

	Email                 string   `json:"email" validate:"required,email"`

	Phone                 string   `json:"phone"`

	PreferredDatetime     string   `json:"preferred_datetime" validate:"required"`

	Message               string   `json:"message"`

	ConsentCommunications []string `json:"consent_communications"`

	ConsentPrivacyTC      string   `json:"consent_privacy_tc" validate:"required"`
}

// BookingResponse is returned after processing the booking form.
type BookingResponse struct {
	Success bool   `json:"success"`

	Message string `json:"message,omitempty"`
}

// Call processes the book viewing form submission.
func (a BookingAction) Call(input BookingInput) (BookingResponse, error) {
	ctx := a.Ctx()
	submittedAt := time.Now().Format("2 January 2006 at 15:04")

	propertyTitle, listingType := resolvePropertyDetails(ctx, input.PropertyRef)

	internalProps := dto.BookViewingInternalEmailProps{
		PropertyRef:       input.PropertyRef,
		PropertyTitle:     propertyTitle,
		PropertyPrice:     input.PropertyPrice,
		PreferredDatetime: input.PreferredDatetime,
		NameTitle:         formatNameTitle(input.NameTitle),
		FirstName:         input.FirstName,
		LastName:          input.LastName,
		Email:             input.Email,
		Phone:             input.Phone,
		Message:           input.Message,
		ConsentData:       formatConsentData(input.ConsentCommunications),
		SubmittedAt:       submittedAt,
	}

	if err := sendBookViewingInternalEmail(ctx, internalProps, listingType); err != nil {
		fmt.Printf("Warning: failed to send internal booking email: %v\n", err)
	}

	if mailchimp.IsConfigured() {
		if err := mailchimp.UpsertMember(ctx, mailchimp.UpsertMemberRequest{
			EmailAddress: input.Email,
			MergeFields:  buildBookViewingMergeFields(input, propertyTitle, listingType),
			Tags:         []string{"book-viewing", "website"},
		}); err != nil {
			fmt.Printf("Warning: failed to upsert Mailchimp member %s: %v\n", input.Email, err)
		}
	}

	a.Response().AddHelper("showToast", "Thank you! Your viewing request has been submitted. We'll be in touch soon to confirm.", "success")
	a.Response().AddHelper("resetForm")

	return BookingResponse{Success: true, Message: "Viewing request submitted successfully"}, nil
}
