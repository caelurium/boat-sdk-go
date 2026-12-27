package api

type Repository struct {
	ID               int     `json:"id,omitzero"`
	DatabaseID       string  `json:"databaseId,omitzero"`
	Name             string  `json:"name,omitzero"`
	FullName         string  `json:"fullName,omitzero"`
	Description      *string `json:"description,omitzero"`
	URL              string  `json:"url,omitzero"`
	Private          bool    `json:"private,omitzero"`
	Permissions      string  `json:"permissions,omitzero"`
	PushedAt         *string `json:"pushedAt,omitzero"`
	LastUserCommitAt *string `json:"lastUserCommitAt,omitzero"`
}

type SelectedRepository struct {
	ID               int     `json:"id,omitzero"`
	DatabaseID       string  `json:"databaseId,omitzero"`
	Name             string  `json:"name,omitzero"`
	FullName         string  `json:"fullName,omitzero"`
	Description      *string `json:"description,omitzero"`
	URL              string  `json:"url,omitzero"`
	Private          bool    `json:"private,omitzero"`
	Permissions      string  `json:"permissions,omitzero"`
	PushedAt         *string `json:"pushedAt,omitzero"`
	LastUserCommitAt *string `json:"lastUserCommitAt,omitzero"`
	BaseBranch       string  `json:"baseBranch,omitzero"`
	SetupRoutineID   *string `json:"setupRoutineId,omitzero"`
	SetupScript      string  `json:"setupScript,omitzero"`
	SetupBlocking    bool    `json:"setupBlocking,omitzero"`
}

type RepositoryInstallation struct {
	Type             string       `json:"type,omitzero"`
	AccountLogin     string       `json:"accountLogin,omitzero"`
	AccountAvatarURL *string      `json:"accountAvatarUrl,omitzero"`
	Repositories     []Repository `json:"repositories,omitzero"`
}

type RepoSelectionRequest struct {
	RepositoryID string  `json:"repositoryId"`
	BaseBranch   *string `json:"baseBranch,omitzero"`
}

type ReposResponse struct {
	OK                   bool                     `json:"ok"`
	Type                 string                   `json:"type"`
	Installations        []RepositoryInstallation `json:"installations"`
	EnvironmentID        string                   `json:"environmentId"`
	SubenvironmentID     *string                  `json:"subenvironmentId,omitzero"`
	SelectedRepositories []SelectedRepository     `json:"selectedRepositories"`
	PageInfo             PageInfo                 `json:"pageInfo,omitzero"`
}

type RepoBranchesResponseBranchesItem struct {
	Name      string `json:"name"`
	Sha       string `json:"sha,omitzero"`
	Protected bool   `json:"protected,omitzero"`
}

type RepoBranchesResponse struct {
	OK       bool                               `json:"ok"`
	Type     string                             `json:"type"`
	Success  bool                               `json:"success,omitzero"`
	Branches []RepoBranchesResponseBranchesItem `json:"branches"`
}

type RepoSelectionResponse struct {
	OK                   bool                 `json:"ok"`
	Type                 string               `json:"type"`
	Success              bool                 `json:"success"`
	EnvironmentID        string               `json:"environmentId"`
	SubenvironmentID     *string              `json:"subenvironmentId,omitzero"`
	SelectedRepositories []SelectedRepository `json:"selectedRepositories"`
}

type ReposParams struct {
	Sync     *bool
	Limit    *int
	Cursor   string
	Sort     string
	Q        string
	Selected *bool
}
