package identity

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/domain"
)

func TestResolveReturnsAuthenticatedUserOrganizations(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/identity/me/organizations" {
			t.Fatalf("path = %q", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer access-token" {
			t.Fatalf("authorization header = %q", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":{"user_id":"user-1","organization_ids":["org-1"]}}`))
	}))
	defer server.Close()

	client, err := NewClient(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	got, err := client.Resolve(context.Background(), "access-token")
	if err != nil {
		t.Fatal(err)
	}
	want := domain.UserIdentity{UserID: "user-1", OrganizationIDs: []string{"org-1"}}
	if got.UserID != want.UserID || len(got.OrganizationIDs) != 1 || got.OrganizationIDs[0] != want.OrganizationIDs[0] {
		t.Fatalf("identity = %+v, want %+v", got, want)
	}
}

func TestResolveMapsUnauthorizedResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	}))
	defer server.Close()

	client, err := NewClient(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Resolve(context.Background(), "expired-token")
	if err != domain.ErrInvalidUserIdentity {
		t.Fatalf("error = %v, want ErrInvalidUserIdentity", err)
	}
}
