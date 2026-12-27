package boat

import (
	"context"

	"github.com/caelurium/boat-sdk-go/api"
)

// ListCredentialProfiles: List credential profiles.
// GET /credential-profiles
func (a API) ListCredentialProfiles(ctx context.Context) (*api.CredentialProfileListResponse, error) {
	e := route("GET", "credential-profiles")
	return call[api.CredentialProfileListResponse](ctx, a, e, nil)
}

// CreateCredentialProfile: Create a credential profile.
// POST /credential-profiles
func (a API) CreateCredentialProfile(ctx context.Context, body api.CreateCredentialProfileRequest) (*api.CredentialProfileResponse, error) {
	e := route("POST", "credential-profiles")
	return call[api.CredentialProfileResponse](ctx, a, e, body)
}

// UpdateCredentialProfile: Update a credential profile.
// PUT /credential-profiles/{profile}
func (a API) UpdateCredentialProfile(ctx context.Context, profile string, body api.UpdateCredentialProfileRequest) (*api.CredentialProfileResponse, error) {
	e := route("PUT", "credential-profiles/{profile}", profile)
	return call[api.CredentialProfileResponse](ctx, a, e, body)
}

// DeleteCredentialProfile: Delete a credential profile.
// DELETE /credential-profiles/{profile}
func (a API) DeleteCredentialProfile(ctx context.Context, profile string) (*api.CredentialProfileDeletedResponse, error) {
	e := route("DELETE", "credential-profiles/{profile}", profile)
	return call[api.CredentialProfileDeletedResponse](ctx, a, e, nil)
}

// SetCredentialProfileKey: Set a credential profile API key.
// PUT /credential-profiles/{profile}/keys/{credential}
func (a API) SetCredentialProfileKey(ctx context.Context, profile string, credential string, body api.SetCredentialKeyRequest) (*api.CredentialProfileResponse, error) {
	e := route("PUT", "credential-profiles/{profile}/keys/{credential}", profile, credential)
	return call[api.CredentialProfileResponse](ctx, a, e, body)
}

// DeleteCredentialProfileKey: Remove a credential profile credential.
// DELETE /credential-profiles/{profile}/keys/{credential}
func (a API) DeleteCredentialProfileKey(ctx context.Context, profile string, credential string) (*api.CredentialProfileResponse, error) {
	e := route("DELETE", "credential-profiles/{profile}/keys/{credential}", profile, credential)
	return call[api.CredentialProfileResponse](ctx, a, e, nil)
}

// ListCredentialAccounts: List the accounts of a credential.
// GET /credential-profiles/{profile}/accounts/{credential}
func (a API) ListCredentialAccounts(ctx context.Context, profile string, credential string) (*api.CredentialAccountsResponse, error) {
	e := route("GET", "credential-profiles/{profile}/accounts/{credential}", profile, credential)
	return call[api.CredentialAccountsResponse](ctx, a, e, nil)
}

// AddCredentialAccount: Add another API key to a credential.
// POST /credential-profiles/{profile}/accounts/{credential}
func (a API) AddCredentialAccount(ctx context.Context, profile string, credential string, body api.SetCredentialKeyRequest) (*api.CredentialAccountsResponse, error) {
	e := route("POST", "credential-profiles/{profile}/accounts/{credential}", profile, credential)
	return call[api.CredentialAccountsResponse](ctx, a, e, body)
}

// SwitchCredentialAccount: Switch a credential to another account.
// PUT /credential-profiles/{profile}/accounts/{credential}/{account}/active
func (a API) SwitchCredentialAccount(ctx context.Context, profile string, credential string, account string) (*api.CredentialAccountsResponse, error) {
	e := route("PUT", "credential-profiles/{profile}/accounts/{credential}/{account}/active", profile, credential, account)
	return call[api.CredentialAccountsResponse](ctx, a, e, nil)
}

// DeleteCredentialAccount: Forget an account of a credential.
// DELETE /credential-profiles/{profile}/accounts/{credential}/{account}
func (a API) DeleteCredentialAccount(ctx context.Context, profile string, credential string, account string) (*api.CredentialAccountsResponse, error) {
	e := route("DELETE", "credential-profiles/{profile}/accounts/{credential}/{account}", profile, credential, account)
	return call[api.CredentialAccountsResponse](ctx, a, e, nil)
}

// SetCredentialProfileCustomAPI: Set a custom API.
// PUT /credential-profiles/{profile}/custom-apis/{name}
func (a API) SetCredentialProfileCustomAPI(ctx context.Context, profile string, name string, body api.SetCustomAPIRequest) (*api.CredentialProfileResponse, error) {
	e := route("PUT", "credential-profiles/{profile}/custom-apis/{name}", profile, name)
	return call[api.CredentialProfileResponse](ctx, a, e, body)
}

// DeleteCredentialProfileCustomAPI: Remove a custom API.
// DELETE /credential-profiles/{profile}/custom-apis/{name}
func (a API) DeleteCredentialProfileCustomAPI(ctx context.Context, profile string, name string) (*api.CredentialProfileResponse, error) {
	e := route("DELETE", "credential-profiles/{profile}/custom-apis/{name}", profile, name)
	return call[api.CredentialProfileResponse](ctx, a, e, nil)
}
