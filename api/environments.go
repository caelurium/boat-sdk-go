package api

import (
	"encoding/json"
)

type SecretFile struct {
	Path     string `json:"path"`
	Contents string `json:"contents"`
}

type SecretsUpdateRequest struct {
	EnvContents *string      `json:"envContents,omitzero"`
	SecretFiles []SecretFile `json:"secretFiles,omitzero"`
}

type SandboxEnvironmentVersionSummary struct {
	ID            string `json:"id"`
	VersionNumber int    `json:"versionNumber"`
	SandboxCount  int    `json:"sandboxCount"`
	CreatedAt     string `json:"createdAt"`
}

type SandboxEnvironment struct {
	ID                     string                             `json:"id"`
	Name                   string                             `json:"name"`
	IsDefault              bool                               `json:"isDefault"`
	LatestVersionID        *string                            `json:"latestVersionId"`
	LatestVersionNumber    int                                `json:"latestVersionNumber,omitzero"`
	SafetyAnsweredAt       *string                            `json:"safetyAnsweredAt,omitzero"`
	SafeForThirdParties    bool                               `json:"safeForThirdParties"`
	PassGitHub             bool                               `json:"passGithub"`
	PassSecrets            bool                               `json:"passSecrets"`
	PassSandboxCredentials bool                               `json:"passSandboxCredentials"`
	PassAgentsCredentials  bool                               `json:"passAgentsCredentials"`
	CredentialProfileID    *string                            `json:"credentialProfileId,omitzero"`
	ProxyAICredentials     bool                               `json:"proxyAiCredentials,omitzero"`
	Access                 ResourceAccess                     `json:"access,omitzero"`
	Network                *EnvironmentNetworkPolicy          `json:"network,omitzero"`
	EnvContents            string                             `json:"envContents"`
	SecretFiles            json.RawMessage                    `json:"secretFiles"`
	SelectedRepositories   []SelectedRepository               `json:"selectedRepositories,omitzero"`
	Versions               []SandboxEnvironmentVersionSummary `json:"versions"`
}

type SandboxEnvironmentListResponse struct {
	OK           bool                 `json:"ok,omitzero"`
	Type         string               `json:"type,omitzero"`
	Environments []SandboxEnvironment `json:"environments"`
}

type SandboxEnvironmentResponse struct {
	Success     bool                `json:"success"`
	Environment *SandboxEnvironment `json:"environment,omitzero"`
}

type CreateSandboxEnvironmentRequest struct {
	Name                string `json:"name"`
	SafeForThirdParties *bool  `json:"safeForThirdParties,omitzero"`
}

type UpdateSandboxEnvironmentRequestRepositoriesItem struct {
	RepositoryID  string  `json:"repositoryId"`
	BaseBranch    *string `json:"baseBranch,omitzero"`
	SetupScript   *string `json:"setupScript,omitzero"`
	SetupBlocking *bool   `json:"setupBlocking,omitzero"`
}

type UpdateSandboxEnvironmentRequest struct {
	Name                   *string                                           `json:"name,omitzero"`
	IsDefault              *bool                                             `json:"isDefault,omitzero"`
	SafeForThirdParties    *bool                                             `json:"safeForThirdParties,omitzero"`
	PassGitHub             *bool                                             `json:"passGithub,omitzero"`
	PassSecrets            *bool                                             `json:"passSecrets,omitzero"`
	PassSandboxCredentials *bool                                             `json:"passSandboxCredentials,omitzero"`
	PassAgentsCredentials  *bool                                             `json:"passAgentsCredentials,omitzero"`
	CredentialProfileID    Nullable[string]                                  `json:"credentialProfileId,omitzero"`
	ProxyAICredentials     *bool                                             `json:"proxyAiCredentials,omitzero"`
	Access                 *ResourceAccessUpdate                             `json:"access,omitzero"`
	Network                Nullable[EnvironmentNetworkPolicy]                `json:"network,omitzero"`
	BasedOnVersion         *int                                              `json:"basedOnVersion,omitzero"`
	EnvContents            *string                                           `json:"envContents,omitzero"`
	SecretFiles            json.RawMessage                                   `json:"secretFiles,omitzero"`
	Repositories           []UpdateSandboxEnvironmentRequestRepositoriesItem `json:"repositories,omitzero"`
}

type UpgradeSandboxEnvironmentRequest struct {
	AgentIDs []string `json:"agentIds,omitzero"`
}

type UpgradeSandboxEnvironmentResponseFailuresItem struct {
	SandboxID *string `json:"sandboxId,omitzero"`
	Error     string  `json:"error,omitzero"` // network_policy_unsupported, network_policy_agent_outdated, network_policy_pending, upgrade_failed, owned_by_your_key
	Message   string  `json:"message,omitzero"`
}

type UpgradeSandboxEnvironmentResponse struct {
	Success         bool                                            `json:"success"`
	Upgraded        int                                             `json:"upgraded"`
	UpgradedLive    int                                             `json:"upgradedLive,omitzero"`
	UpgradedStopped int                                             `json:"upgradedStopped,omitzero"`
	Failed          int                                             `json:"failed"`
	Failures        []UpgradeSandboxEnvironmentResponseFailuresItem `json:"failures,omitzero"`
	LatestVersionID string                                          `json:"latestVersionId,omitzero"`
}

type EnvironmentItemChangeResponse struct {
	Success       bool   `json:"success"`
	VersionID     string `json:"versionId,omitzero"`
	VersionNumber int    `json:"versionNumber,omitzero"`
}

type EnvironmentNetworkPolicy struct {
	Mode         string   `json:"mode,omitzero"` // open, deny, allow
	Allow        []string `json:"allow,omitzero"`
	Inbound      string   `json:"inbound,omitzero"` // open, boat-only
	InboundAllow []string `json:"inboundAllow,omitzero"`
	HTTPSAllow   []string `json:"httpsAllow,omitzero"`
}

type SecretsResponse struct {
	OK               bool                       `json:"ok"`
	Type             string                     `json:"type"`
	Success          bool                       `json:"success,omitzero"`
	EnvironmentID    string                     `json:"environmentId"`
	SubenvironmentID string                     `json:"subenvironmentId,omitzero"`
	EnvContents      string                     `json:"envContents"`
	SecretFiles      []SecretFile               `json:"secretFiles"`
	Pushed           map[string]json.RawMessage `json:"pushed,omitzero"`
}

type EnvironmentsParams struct {
	Org     string
	Include []string
}

type CreateEnvironmentParams struct {
	Org string
}

type UpdateEnvironmentParams struct {
	Org     string
	Include []string
}

type DeleteEnvironmentParams struct {
	Org string
}

type UpgradeEnvironmentParams struct {
	Org string
}

type SetEnvironmentVarParams struct {
	Org string
}

type SetEnvironmentVarRequest struct {
	Value string `json:"value"`
}

type DeleteEnvironmentVarParams struct {
	Org string
}

type SetEnvironmentSecretFileParams struct {
	Org string
}

type SetEnvironmentSecretFileRequest struct {
	Path     string `json:"path"`
	Contents string `json:"contents"`
}

type DeleteEnvironmentSecretFileParams struct {
	Org  string
	Path string
}

type AddEnvironmentRepoParams struct {
	Org string
}

type AddEnvironmentRepoRequest struct {
	RepositoryID string  `json:"repositoryId"`
	BaseBranch   *string `json:"baseBranch,omitzero"`
}

type DeleteEnvironmentRepoParams struct {
	Org string
}

func (SecretFile) String() string             { return "[redacted SecretFile]" }
func (SecretFile) GoString() string           { return "[redacted SecretFile]" }
func (SecretsResponse) String() string        { return "[redacted SecretsResponse]" }
func (SecretsResponse) GoString() string      { return "[redacted SecretsResponse]" }
func (SecretsUpdateRequest) String() string   { return "[redacted SecretsUpdateRequest]" }
func (SecretsUpdateRequest) GoString() string { return "[redacted SecretsUpdateRequest]" }
func (SetEnvironmentSecretFileRequest) String() string {
	return "[redacted SetEnvironmentSecretFileRequest]"
}
func (SetEnvironmentSecretFileRequest) GoString() string {
	return "[redacted SetEnvironmentSecretFileRequest]"
}
func (SetEnvironmentVarRequest) String() string   { return "[redacted SetEnvironmentVarRequest]" }
func (SetEnvironmentVarRequest) GoString() string { return "[redacted SetEnvironmentVarRequest]" }
