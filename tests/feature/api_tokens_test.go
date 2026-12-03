package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersCanCreateListAndRevokeAPITokens(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&owner).Get("/settings/tokens").AssertOK().AssertInertia("Tokens/Index")

	client.ActingAs(&owner).From("/settings/tokens").Post("/settings/tokens", url.Values{
		"name":            {"CLI Prod"},
		"expires_in_days": {"30"},
	}).AssertRedirect("/settings/tokens")

	token, err := model.Query[models.APIToken]().WhereEq("user_id", owner.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if token.Name != "CLI Prod" || !strings.HasPrefix(token.TokenPrefix, "lrv_") || token.ExpiresAt == nil {
		t.Fatalf("unexpected stored token: %+v", token)
	}

	// Ensure created hash matches SHA-256 hex digest length
	if len(token.TokenHash) != len(actions.HashAPIToken("sample")) {
		t.Fatalf("unexpected token_hash length: %d", len(token.TokenHash))
	}

	// Other user cannot revoke owner's token
	client.ActingAs(&other).Delete(fmt.Sprintf("/settings/tokens/%d", token.ID)).AssertNotFound()

	// Owner revokes token
	client.ActingAs(&owner).From("/settings/tokens").
		Delete(fmt.Sprintf("/settings/tokens/%d", token.ID)).
		AssertRedirect("/settings/tokens")

	client.AssertDatabaseMissing("api_tokens", db.Values{"id": token.ID})
}
