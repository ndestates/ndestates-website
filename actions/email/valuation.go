package email

import (
	"fmt"
	"nd-estates-website/internal/dto"
	"nd-estates-website/internal/mailchimp"
	"time"

	"piko.sh/piko"
)

// ValuationAction handles property valuation form submissions.
type ValuationAction struct {
	piko.ActionMetadata
}

// CaptchaConfig marks this action as requiring captcha verification.
func (ValuationAction) CaptchaConfig() *piko.CaptchaConfig {
	return &piko.CaptchaConfig{Provider: "turnstile"}
}

// ValuationInput contains the form fields submitted by the valuation form.
type ValuationInput struct {
	ValuationType         string   `json:"valuation_type" validate:"required"`

	PreferredDatetime     string   `json:"preferred_datetime" validate:"required"`

	NameTitle             string   `json:"name_title"`

	FirstName             string   `json:"firstname" validate:"required"`

	LastName              string   `json:"lastname" validate:"required"`

	Email                 string   `json:"email" validate:"required,email"`

	Phone                 string   `json:"phone"`

	Address               string   `json:"address" validate:"required"`

	Bedrooms              string   `json:"bedrooms"`

	Bathrooms             string   `json:"bathrooms"`

	Notes                 string   `json:"notes"`

	ConsentCommunications []string `json:"consent_communications"`

	ConsentPrivacyTC      string   `json:"consent_privacy_tc" validate:"required"`
}

// ValuationResponse is returned after processing the valuation form.
type ValuationResponse struct {
	Success bool   `json:"success"`

	Message string `json:"message,omitempty"`
}

// Call processes the valuation form submission.
func (a ValuationAction) Call(input ValuationInput) (ValuationResponse, error) {
	ctx := a.Ctx()
	submittedAt := time.Now().Format("2 January 2006 at 15:04")

	sourcePage := "/services/valuation"
	switch input.ValuationType {
	case "sale":
		sourcePage = "/services/sales"
	case "lettings":
		sourcePage = "/services/letting-only"
	case "sale-rental":
		sourcePage = "/services/lettings-management"
	}

	internalProps := dto.ValuationInternalEmailProps{
		ValuationType:     formatValuationType(input.ValuationType),
		PreferredDatetime: input.PreferredDatetime,
		NameTitle:         formatNameTitle(input.NameTitle),
		FirstName:         input.FirstName,
		LastName:          input.LastName,
		Email:             input.Email,
		Phone:             input.Phone,
		Address:           input.Address,
		Bedrooms:          formatRoomCount(input.Bedrooms),
		Bathrooms:         formatRoomCount(input.Bathrooms),
		Notes:             input.Notes,
		ConsentData:       formatConsentData(input.ConsentCommunications),
		SubmittedAt:       submittedAt,
		SourcePage:        sourcePage,
	}

	if err := sendValuationInternalEmail(ctx, internalProps, input.ValuationType); err != nil {
		fmt.Printf("Warning: failed to send internal valuation email: %v\n", err)
	}

	if mailchimp.IsConfigured() {
		if err := mailchimp.UpsertMember(ctx, mailchimp.UpsertMemberRequest{
			EmailAddress: input.Email,
			MergeFields:  buildValuationMergeFields(input),
			Tags:         []string{"valuation", "website"},
		}); err != nil {
			fmt.Printf("Warning: failed to upsert Mailchimp member %s: %v\n", input.Email, err)
		}
	}

	a.Response().AddHelper("showToast", "Thank you! Your valuation request has been received. We'll be in touch soon.", "success")
	a.Response().AddHelper("resetForm")

	return ValuationResponse{Success: true, Message: "Valuation request submitted successfully"}, nil
}
