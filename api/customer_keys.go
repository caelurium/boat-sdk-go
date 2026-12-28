package api

import (
	"encoding/json"
)

type SealedJSON struct {
	SealedJSON string `json:"$sealedJson"`
}

type CustomerKeyStatusPlan struct {
	Allowed             bool `json:"allowed,omitzero"`
	RequiredPlanDollars int  `json:"requiredPlanDollars,omitzero"`
}

type CustomerKeyStatusKey struct {
	ID          string `json:"id"`
	PublicKey   string `json:"publicKey"`
	Fingerprint string `json:"fingerprint"`
	CreatedAt   string `json:"createdAt"`
}

type CustomerKeyStatusRotation struct {
	Remaining int `json:"remaining"`
}

type CustomerKeyStatusOldKeysItem struct {
	ID          string `json:"id"`
	PublicKey   string `json:"publicKey"`
	Fingerprint string `json:"fingerprint"`
	DataKeys    int    `json:"dataKeys"`
}

type CustomerKeyStatusKeysItem struct {
	ID          string  `json:"id"`
	PublicKey   string  `json:"publicKey"`
	Fingerprint string  `json:"fingerprint"`
	CreatedAt   string  `json:"createdAt"`
	RetiredAt   *string `json:"retiredAt"`
	Active      bool    `json:"active"`
	DataKeys    int     `json:"dataKeys"`
}

type CustomerKeyStatusPasskeysItem struct {
	ID         string  `json:"id"`
	Label      string  `json:"label"`
	CreatedAt  string  `json:"createdAt"`
	LastUsedAt *string `json:"lastUsedAt"`
}

type CustomerKeyStatus struct {
	Enabled                    bool                            `json:"enabled"`
	Scope                      string                          `json:"scope,omitzero"` // personal, organization
	Plan                       CustomerKeyStatusPlan           `json:"plan,omitzero"`
	Key                        *CustomerKeyStatusKey           `json:"key"`
	Rotation                   *CustomerKeyStatusRotation      `json:"rotation"`
	LockedDataWithoutActiveKey int                             `json:"lockedDataWithoutActiveKey"`
	OldKeys                    []CustomerKeyStatusOldKeysItem  `json:"oldKeys,omitzero"`
	Keys                       []CustomerKeyStatusKeysItem     `json:"keys"`
	Passkeys                   []CustomerKeyStatusPasskeysItem `json:"passkeys"`
}

type CustomerKeyRegisterRequestProof struct {
	Token  string `json:"token"`
	Answer string `json:"answer"`
}

type CustomerKeyRegisterRequestOwner struct {
	SignPub *string `json:"signPub,omitzero"`
	Sig     *string `json:"sig,omitzero"`
}

type CustomerKeyRegisterRequest struct {
	PublicKey           string                           `json:"publicKey"`
	Proof               CustomerKeyRegisterRequestProof  `json:"proof"`
	KeepsSetupScripts   *int                             `json:"keepsSetupScripts,omitzero"` // 2
	ResealsEnvironments *bool                            `json:"resealsEnvironments,omitzero"`
	Owner               *CustomerKeyRegisterRequestOwner `json:"owner,omitzero"`
}

type CustomerKeyWrap struct {
	ID        string `json:"id"`
	KeyID     string `json:"keyId"`
	Wrapped   string `json:"wrapped"`
	LocalOnly bool   `json:"localOnly,omitzero"`
}

type KeyRequiredErrorError struct {
	Code    string                     `json:"code"`
	Message string                     `json:"message"`
	Status  int                        `json:"status"`
	Details map[string]json.RawMessage `json:"details,omitzero"`
}

type KeyRequiredError struct {
	OK        bool                  `json:"ok"`
	Type      string                `json:"type"`
	Status    int                   `json:"status"`
	Code      string                `json:"code"`
	Message   string                `json:"message"`
	RequestID string                `json:"requestId"`
	Error     KeyRequiredErrorError `json:"error"`
	Wraps     []CustomerKeyWrap     `json:"wraps"`
}

type GetCustomerKeyParams struct {
	XBoatOrg string
	For      string
}

type EnableCustomerKeyResponsePlan struct {
	Allowed             bool `json:"allowed,omitzero"`
	RequiredPlanDollars int  `json:"requiredPlanDollars,omitzero"`
}

type EnableCustomerKeyResponseKey struct {
	ID          string `json:"id"`
	PublicKey   string `json:"publicKey"`
	Fingerprint string `json:"fingerprint"`
	CreatedAt   string `json:"createdAt"`
}

type EnableCustomerKeyResponseRotation struct {
	Remaining int `json:"remaining"`
}

type EnableCustomerKeyResponseOldKeysItem struct {
	ID          string `json:"id"`
	PublicKey   string `json:"publicKey"`
	Fingerprint string `json:"fingerprint"`
	DataKeys    int    `json:"dataKeys"`
}

type EnableCustomerKeyResponseKeysItem struct {
	ID          string  `json:"id"`
	PublicKey   string  `json:"publicKey"`
	Fingerprint string  `json:"fingerprint"`
	CreatedAt   string  `json:"createdAt"`
	RetiredAt   *string `json:"retiredAt"`
	Active      bool    `json:"active"`
	DataKeys    int     `json:"dataKeys"`
}

type EnableCustomerKeyResponsePasskeysItem struct {
	ID         string  `json:"id"`
	Label      string  `json:"label"`
	CreatedAt  string  `json:"createdAt"`
	LastUsedAt *string `json:"lastUsedAt"`
}

type EnableCustomerKeyResponseOwnerRotation struct {
	Started int `json:"started,omitzero"`
}

type EnableCustomerKeyResponseRemovedSetupScriptsItemWrap struct {
	ID      string `json:"id"`
	Wrapped string `json:"wrapped"`
}

type EnableCustomerKeyResponseRemovedSetupScriptsItem struct {
	Environment    string                                                `json:"environment"`
	EnvironmentID  string                                                `json:"environmentId"`
	Version        int                                                   `json:"version"`
	Repository     string                                                `json:"repository"`
	Script         string                                                `json:"script,omitzero"`
	SealedScript   string                                                `json:"sealedScript,omitzero"`
	SealedEnvelope string                                                `json:"sealedEnvelope,omitzero"`
	Wrap           *EnableCustomerKeyResponseRemovedSetupScriptsItemWrap `json:"wrap,omitzero"`
}

type EnableCustomerKeyResponse struct {
	Enabled                    bool                                               `json:"enabled"`
	Scope                      string                                             `json:"scope,omitzero"` // personal, organization
	Plan                       EnableCustomerKeyResponsePlan                      `json:"plan,omitzero"`
	Key                        *EnableCustomerKeyResponseKey                      `json:"key"`
	Rotation                   *EnableCustomerKeyResponseRotation                 `json:"rotation"`
	LockedDataWithoutActiveKey int                                                `json:"lockedDataWithoutActiveKey"`
	OldKeys                    []EnableCustomerKeyResponseOldKeysItem             `json:"oldKeys,omitzero"`
	Keys                       []EnableCustomerKeyResponseKeysItem                `json:"keys"`
	Passkeys                   []EnableCustomerKeyResponsePasskeysItem            `json:"passkeys"`
	OwnerRotation              *EnableCustomerKeyResponseOwnerRotation            `json:"ownerRotation,omitzero"`
	RemovedAICredentials       []string                                           `json:"removedAiCredentials,omitzero"`
	RemovedSetupScripts        []EnableCustomerKeyResponseRemovedSetupScriptsItem `json:"removedSetupScripts,omitzero"`
}

type DisableCustomerKeyRequest struct {
	Forget  *bool   `json:"forget,omitzero"`
	Confirm *string `json:"confirm,omitzero"`
}

type CustomerKeyChallengeRequest struct {
	PublicKey string `json:"publicKey"`
}

type CustomerKeyChallengeResponse struct {
	Challenge string `json:"challenge"`
	Token     string `json:"token"`
	ExpiresAt string `json:"expiresAt"`
}

type ListCustomerKeyRewrapsParams struct {
	Limit *int
	After string
}

type ListCustomerKeyRewrapsResponse struct {
	Wraps []CustomerKeyWrap `json:"wraps"`
	Next  *string           `json:"next,omitzero"`
}

type StoreCustomerKeyRewrapsRequestItemsItem struct {
	ID       string `json:"id"`
	Wrapped  string `json:"wrapped"`
	KeyCheck string `json:"keyCheck"`
}

type StoreCustomerKeyRewrapsRequest struct {
	Items []StoreCustomerKeyRewrapsRequestItemsItem `json:"items"`
}

type StoreCustomerKeyRewrapsResponse struct {
	Updated   int `json:"updated"`
	Remaining int `json:"remaining"`
}

func (CustomerKeyChallengeResponse) String() string { return "[redacted CustomerKeyChallengeResponse]" }
func (CustomerKeyChallengeResponse) GoString() string {
	return "[redacted CustomerKeyChallengeResponse]"
}
