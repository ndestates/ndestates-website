package mailchimp

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
)

// Merge field tag constants matching the Mailchimp audience configuration.
const (
	MergeFieldFName           = "FNAME"

	MergeFieldLName           = "LNAME"

	MergeFieldFullName        = "FULLNAME"

	MergeFieldTitle           = "TITLE"

	MergeFieldSalutation      = "SALUTATION"

	MergeFieldTelephone       = "TELEPHONE"

	MergeFieldEmail           = "EMAIL"

	MergeFieldLooking         = "LOOKING"

	MergeFieldPrice           = "PRICE"

	MergeFieldMessage         = "MESSAGE"

	MergeFieldSource          = "SOURCE"

	MergeFieldCreateDate      = "CREATEDATE"

	MergeFieldAmendDate       = "AMENDDATE"

	MergeFieldActive          = "ACTIVE"

	MergeFieldTandCs          = "TANDCS"

	MergeFieldPrivacy         = "PRIVACY"

	MergeFieldEmailConsent    = "EMCNST"

	MergeFieldSMSConsent      = "SMSCNST"

	MergeFieldTelConsent      = "TCONSENT"

	MergeFieldBaths           = "BATHS"

	MergeFieldBeds            = "BEDS"

	MergeFieldTotalBeds       = "TBEDS"

	MergeFieldArea            = "AREA"

	MergeFieldViewingProperty = "MMERGE6"

	MergeFieldViewingTimes    = "MMERGE32"

	MergeFieldListingID       = "MMERGE41"
)

// UpsertMemberRequest is the payload for creating or updating an audience member.
type UpsertMemberRequest struct {
	EmailAddress string

	MergeFields  map[string]string

	Tags         []string
}

// upsertPayload is the JSON body sent to Mailchimp's PUT member endpoint.
type upsertPayload struct {
	EmailAddress string            `json:"email_address"`

	Status       string            `json:"status"`

	StatusIfNew  string            `json:"status_if_new"`

	MergeFields  map[string]string `json:"merge_fields,omitempty"`
}

type tagRequest struct {
	Tags []tagEntry `json:"tags"`
}

type tagEntry struct {
	Name   string `json:"name"`

	Status string `json:"status"`
}

// UpsertMember creates or updates a Mailchimp audience member and applies tags.
// If the member is unsubscribed, they will be re-subscribed.
func UpsertMember(ctx context.Context, req UpsertMemberRequest) error {
	if globalClient == nil {
		return fmt.Errorf("mailchimp client not initialised")
	}

	hash := subscriberHash(req.EmailAddress)
	path := fmt.Sprintf("/lists/%s/members/%s", globalClient.listID, hash)

	payload := upsertPayload{
		EmailAddress: req.EmailAddress,
		Status:       "subscribed",
		StatusIfNew:  "subscribed",
		MergeFields:  req.MergeFields,
	}

	_, err := globalClient.do(ctx, http.MethodPut, path, payload)
	if err != nil {
		return fmt.Errorf("upserting member: %w", err)
	}

	if len(req.Tags) > 0 {
		tagsPath := fmt.Sprintf("/lists/%s/members/%s/tags", globalClient.listID, hash)
		entries := make([]tagEntry, len(req.Tags))
		for i, t := range req.Tags {
			entries[i] = tagEntry{Name: t, Status: "active"}
		}
		_, err = globalClient.do(ctx, http.MethodPost, tagsPath, tagRequest{Tags: entries})
		if err != nil {
			return fmt.Errorf("applying tags to member: %w", err)
		}
	}

	return nil
}

// subscriberHash returns the MD5 hex digest of the lowercased, trimmed email address.
func subscriberHash(email string) string {
	hash := md5.Sum([]byte(strings.ToLower(strings.TrimSpace(email))))
	return hex.EncodeToString(hash[:])
}
