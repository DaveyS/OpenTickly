package domain

import (
	"errors"
	"testing"
)

// Fork: claude.ai's client metadata document (as served on 17 Dec 2026)
// declares a grant type OpenTickly does not support. Unsupported extra grant
// types are ignored; the token endpoint never issues them anyway.
func TestParseClientMetadataDocumentAcceptsClaude(t *testing.T) {
	id := "https://claude.ai/oauth/mcp-oauth-client-metadata"
	document := `{"client_id":"https://claude.ai/oauth/mcp-oauth-client-metadata","client_name":"Claude","client_uri":"https://claude.ai","redirect_uris":["https://claude.ai/api/mcp/auth_callback"],"grant_types":["authorization_code","refresh_token","urn:ietf:params:oauth:grant-type:jwt-bearer"],"response_types":["code"],"token_endpoint_auth_method":"none"}`

	client, err := ParseClientMetadataDocument(id, []byte(document))
	if err != nil {
		t.Fatalf("claude.ai metadata rejected: %v", err)
	}
	if client.Name != "Claude" || len(client.RedirectURIs) != 1 {
		t.Fatalf("client = %+v", client)
	}
}

func TestClientMetadataStillNeedsTheAuthorizationCodeGrant(t *testing.T) {
	id := "https://e.example.com/client.json"
	document := `{"client_id":"` + id + `","client_name":"E","redirect_uris":["https://e.example.com/cb"],"grant_types":["refresh_token","urn:ietf:params:oauth:grant-type:jwt-bearer"]}`
	if _, err := ParseClientMetadataDocument(id, []byte(document)); !errors.Is(err, ErrInvalidClientMetadata) {
		t.Fatalf("document without authorization_code accepted: err = %v", err)
	}
}
