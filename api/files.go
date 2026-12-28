package api

type FileReadResponse struct {
	OK       bool   `json:"ok"`
	Type     string `json:"type"`
	Success  bool   `json:"success"`
	Path     string `json:"path"`
	Encoding string `json:"encoding"` // utf8, base64
	Size     int    `json:"size"`
	Content  string `json:"content"`
}

type FileWriteRequest struct {
	Path     string  `json:"path"`
	Content  string  `json:"content"`
	Encoding *string `json:"encoding,omitzero"` // utf8, base64
}

type FileWriteResponse struct {
	OK       bool   `json:"ok"`
	Type     string `json:"type"`
	Success  bool   `json:"success"`
	Path     string `json:"path"`
	Encoding string `json:"encoding"` // utf8, base64
	Size     int    `json:"size"`
}

type FileEntry struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	IsDir      bool   `json:"isDir"`
	IsSymlink  bool   `json:"isSymlink"`
	Size       int    `json:"size"`
	Mode       string `json:"mode"`
	ModifiedAt string `json:"modifiedAt"`
}

type FileListResponse struct {
	OK        bool        `json:"ok"`
	Type      string      `json:"type"`
	Success   bool        `json:"success,omitzero"`
	Path      string      `json:"path"`
	Files     []FileEntry `json:"files"`
	Truncated bool        `json:"truncated"`
}

type FileInfoResponse struct {
	OK         bool   `json:"ok"`
	Type       string `json:"type"` // file.info, folder.created, file.permissions_set
	Name       string `json:"name"`
	Path       string `json:"path"`
	IsDir      bool   `json:"isDir"`
	IsSymlink  bool   `json:"isSymlink"`
	Size       int    `json:"size"`
	Mode       string `json:"mode"`
	ModifiedAt string `json:"modifiedAt"`
	Success    bool   `json:"success,omitzero"`
}

type FileSearchResponse struct {
	OK        bool     `json:"ok"`
	Type      string   `json:"type"`
	Success   bool     `json:"success,omitzero"`
	Files     []string `json:"files"`
	Truncated bool     `json:"truncated"`
	Errors    []string `json:"errors,omitzero"`
}

type FileFindResponseMatchesItem struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Content string `json:"content"`
}

type FileFindResponse struct {
	OK        bool                          `json:"ok"`
	Type      string                        `json:"type"`
	Success   bool                          `json:"success,omitzero"`
	Matches   []FileFindResponseMatchesItem `json:"matches"`
	Truncated bool                          `json:"truncated"`
	Errors    []string                      `json:"errors,omitzero"`
}

type FileChangesResponseCheckoutsItemChangesItem struct {
	Path   string `json:"path"`
	Status string `json:"status"` // added, modified, deleted, renamed, untracked
	From   string `json:"from,omitzero"`
}

type FileChangesResponseCheckoutsItem struct {
	Path    string                                        `json:"path"`
	Branch  *string                                       `json:"branch"`
	Changes []FileChangesResponseCheckoutsItemChangesItem `json:"changes"`
}

type FileChangesResponse struct {
	OK        bool                               `json:"ok"`
	Type      string                             `json:"type"`
	Success   bool                               `json:"success,omitzero"`
	Checkouts []FileChangesResponseCheckoutsItem `json:"checkouts"`
	Truncated bool                               `json:"truncated"`
}

type FileFolderRequest struct {
	Path string  `json:"path"`
	Mode *string `json:"mode,omitzero"`
}

type FileMoveRequest struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Overwrite   *bool  `json:"overwrite,omitzero"`
}

type FileMoveResponse struct {
	OK          bool   `json:"ok"`
	Type        string `json:"type"`
	Success     bool   `json:"success,omitzero"`
	Path        string `json:"path"`
	Destination string `json:"destination"`
}

type FilePermissionsRequest struct {
	Path string `json:"path"`
	Mode string `json:"mode"`
}

type FileReplaceRequest struct {
	Paths    []string `json:"paths"`
	Pattern  string   `json:"pattern"`
	NewValue string   `json:"newValue"`
}

type FileReplaceResponseResultsItem struct {
	File         string `json:"file"`
	Success      bool   `json:"success"`
	Replacements int    `json:"replacements,omitzero"`
	Error        string `json:"error,omitzero"`
}

type FileReplaceResponse struct {
	OK      bool                             `json:"ok"`
	Type    string                           `json:"type"`
	Success bool                             `json:"success,omitzero"`
	Results []FileReplaceResponseResultsItem `json:"results"`
}

type FileDeleteResponse struct {
	OK      bool   `json:"ok"`
	Type    string `json:"type"`
	Success bool   `json:"success,omitzero"`
	Path    string `json:"path"`
}

type FileURLRequest struct {
	Path       string `json:"path"`
	TTLSeconds *int   `json:"ttlSeconds,omitzero"`
}

type FileURLResponse struct {
	OK        bool   `json:"ok"`
	Type      string `json:"type"` // file.download_url, file.upload_url
	URL       string `json:"url"`
	Method    string `json:"method"` // GET, PUT
	Path      string `json:"path"`
	ExpiresAt string `json:"expiresAt"`
}

type ReadFileParams struct {
	Path     string
	Encoding string
}

type DeleteFileParams struct {
	Path      string
	Recursive *bool
}

type ListFilesParams struct {
	Path string
}

type GetFileInfoParams struct {
	Path string
}

type SearchFilesParams struct {
	Path    string
	Pattern string
}

type FindInFilesParams struct {
	Path    string
	Pattern string
	Regex   *bool
}

type ReadFileBaseParams struct {
	Path string
}

type ArtifactParams struct {
	Path string
}

func (FileURLResponse) String() string   { return "[redacted FileURLResponse]" }
func (FileURLResponse) GoString() string { return "[redacted FileURLResponse]" }
