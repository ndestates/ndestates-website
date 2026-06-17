package email

import (
	"fmt"
	"nd-estates-website/internal/dto"
	"nd-estates-website/internal/mailchimp"
	"time"

	"piko.sh/piko"
)

// ContactAction handles contact form submissions.
type ContactAction struct {
	piko.ActionMetadata
}

// CaptchaConfig marks this action as requiring captcha verification.
func (ContactAction) CaptchaConfig() *piko.CaptchaConfig {
	return &piko.CaptchaConfig{Provider: "turnstile"}
}

// ContactInput contains the form fields submitted by the contact form.
type ContactInput struct {
	NameTitle             string   `json:"name_title"`

	FirstName             string   `json:"firstname" validate:"required"`

	LastName              string   `json:"lastname" validate:"required"`

	Email                 string   `json:"email" validate:"required,email"`

	Phone                 string   `json:"phone"`

	Message               string   `json:"message" validate:"required"`

	ConsentCommunications []string `json:"consent_communications"`

	ConsentPrivacyTC      string   `json:"consent_privacy_tc" validate:"required"`
}

// ContactResponse is returned after processing the contact form.
type ContactResponse struct {
	Success bool   `json:"success"`

	Message string `json:"message,omitempty"`
}

// Call processes the contact form submission.
func (a ContactAction) Call(input ContactInput) (ContactResponse, error) {
	ctx := a.Ctx()
	submittedAt := time.Now().Format("2 January 2006 at 15:04")

	internalProps := dto.ContactInternalEmailProps{
		NameTitle:   formatNameTitle(input.NameTitle),
		FirstName:   input.FirstName,
		LastName:    input.LastName,
		Email:       input.Email,
		Phone:       input.Phone,
		Message:     input.Message,
		ConsentData: formatConsentData(input.ConsentCommunications),
		SubmittedAt: submittedAt,
	}

	if err := sendContactInternalEmail(ctx, internalProps); err != nil {
		fmt.Printf("Warning: failed to send internal contact email: %v\n", err)
	}

	if mailchimp.IsConfigured() {
		if err := mailchimp.UpsertMember(ctx, mailchimp.UpsertMemberRequest{
			EmailAddress: input.Email,
			MergeFields:  buildContactMergeFields(input),
			Tags:         []string{"contact", "website"},
		}); err != nil {
			fmt.Printf("Warning: failed to upsert Mailchimp member %s: %v\n", input.Email, err)
		}
	}

	a.Response().AddHelper("showToast", "Thank you! Your message has been sent. We'll be in touch soon.", "success")
	a.Response().AddHelper("resetForm")

	return ContactResponse{Success: true, Message: "Contact form submitted successfully"}, nil
}
