package mailchimp

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestSubscriberHash(t *testing.T) {
	tests := []struct {
		email    string
		expected string
	}{

		{"test@example.com", "55502f40dc8b7c769880b10874abc9d0"},

		{"Test@Example.COM", "55502f40dc8b7c769880b10874abc9d0"},

		{"  test@example.com  ", "55502f40dc8b7c769880b10874abc9d0"},
	}

	for _, tt := range tests {
		got := subscriberHash(tt.email)
		if got != tt.expected {
			t.Errorf("subscriberHash(%q) = %q, want %q", tt.email, got, tt.expected)
		}
	}
}

func TestExtractDataCenter(t *testing.T) {
	tests := []struct {
		apiKey  string
		want    string
		wantErr bool
	}{
		{"abc123-us21", "us21", false},
		{"some-long-key-eu5", "eu5", false},
		{"nodashinkey", "", true},
		{"trailingdash-", "", true},
		{"", "", true},
	}

	for _, tt := range tests {
		got, err := extractDataCenter(tt.apiKey)
		if (err != nil) != tt.wantErr {
			t.Errorf("extractDataCenter(%q) error = %v, wantErr %v", tt.apiKey, err, tt.wantErr)
			continue
		}
		if got != tt.want {
			t.Errorf("extractDataCenter(%q) = %q, want %q", tt.apiKey, got, tt.want)
		}
	}
}

func TestUpsertMember_RequestBody(t *testing.T) {
	var capturedMethod, capturedPath string
	var capturedBody []byte
	var capturedAuth string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedMethod = r.Method
		capturedPath = r.URL.Path
		capturedBody, _ = io.ReadAll(r.Body)
		_, pass, _ := r.BasicAuth()
		capturedAuth = pass
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	}))
	defer server.Close()

	clientOnce = sync.Once{}
	globalClient = &Client{
		baseURL:    server.URL,
		apiKey:     "test-key-us21",
		listID:     "list123",
		httpClient: server.Client(),
	}
	defer func() {
		globalClient = nil
		clientOnce = sync.Once{}
	}()

	err := UpsertMember(context.Background(), UpsertMemberRequest{
		EmailAddress: "user@example.com",
		MergeFields: map[string]string{
			"FNAME": "Jane",
			"LNAME": "Doe",
		},
	})
	if err != nil {
		t.Fatalf("UpsertMember() error = %v", err)
	}

	if capturedMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", capturedMethod)
	}

	expectedHash := subscriberHash("user@example.com")
	expectedPath := "/lists/list123/members/" + expectedHash
	if capturedPath != expectedPath {
		t.Errorf("path = %q, want %q", capturedPath, expectedPath)
	}

	if capturedAuth != "test-key-us21" {
		t.Errorf("auth = %q, want %q", capturedAuth, "test-key-us21")
	}

	var payload upsertPayload
	if err := json.Unmarshal(capturedBody, &payload); err != nil {
		t.Fatalf("failed to unmarshal request body: %v", err)
	}

	if payload.Status != "subscribed" {
		t.Errorf("status = %q, want %q", payload.Status, "subscribed")
	}
	if payload.StatusIfNew != "subscribed" {
		t.Errorf("status_if_new = %q, want %q", payload.StatusIfNew, "subscribed")
	}
	if payload.MergeFields["FNAME"] != "Jane" {
		t.Errorf("FNAME = %q, want %q", payload.MergeFields["FNAME"], "Jane")
	}
	if payload.MergeFields["LNAME"] != "Doe" {
		t.Errorf("LNAME = %q, want %q", payload.MergeFields["LNAME"], "Doe")
	}
}

func TestUpsertMember_Tags(t *testing.T) {
	var requests []struct {
		method string
		path   string
		body   []byte
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		requests = append(requests, struct {
			method string
			path   string
			body   []byte
		}{r.Method, r.URL.Path, body})
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	}))
	defer server.Close()

	clientOnce = sync.Once{}
	globalClient = &Client{
		baseURL:    server.URL,
		apiKey:     "test-key-us21",
		listID:     "list123",
		httpClient: server.Client(),
	}
	defer func() {
		globalClient = nil
		clientOnce = sync.Once{}
	}()

	err := UpsertMember(context.Background(), UpsertMemberRequest{
		EmailAddress: "user@example.com",
		Tags:         []string{"contact", "website"},
	})
	if err != nil {
		t.Fatalf("UpsertMember() error = %v", err)
	}

	if len(requests) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(requests))
	}

	if requests[1].method != http.MethodPost {
		t.Errorf("tags request method = %q, want POST", requests[1].method)
	}

	expectedHash := subscriberHash("user@example.com")
	expectedTagsPath := "/lists/list123/members/" + expectedHash + "/tags"
	if requests[1].path != expectedTagsPath {
		t.Errorf("tags path = %q, want %q", requests[1].path, expectedTagsPath)
	}

	var tagReq tagRequest
	if err := json.Unmarshal(requests[1].body, &tagReq); err != nil {
		t.Fatalf("failed to unmarshal tags body: %v", err)
	}

	if len(tagReq.Tags) != 2 {
		t.Fatalf("expected 2 tags, got %d", len(tagReq.Tags))
	}
	if tagReq.Tags[0].Name != "contact" || tagReq.Tags[0].Status != "active" {
		t.Errorf("tag[0] = %+v, want {Name:contact Status:active}", tagReq.Tags[0])
	}
	if tagReq.Tags[1].Name != "website" || tagReq.Tags[1].Status != "active" {
		t.Errorf("tag[1] = %+v, want {Name:website Status:active}", tagReq.Tags[1])
	}
}

func TestUpsertMember_APIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"type":"https://mailchimp.com/developer/marketing/docs/errors/","title":"Invalid Resource","status":400,"detail":"The resource submitted could not be validated."}`))
	}))
	defer server.Close()

	clientOnce = sync.Once{}
	globalClient = &Client{
		baseURL:    server.URL,
		apiKey:     "test-key-us21",
		listID:     "list123",
		httpClient: server.Client(),
	}
	defer func() {
		globalClient = nil
		clientOnce = sync.Once{}
	}()

	err := UpsertMember(context.Background(), UpsertMemberRequest{
		EmailAddress: "user@example.com",
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !strings.Contains(err.Error(), "The resource submitted could not be validated") {
		t.Errorf("error = %q, want to contain Mailchimp detail message", err.Error())
	}
}
