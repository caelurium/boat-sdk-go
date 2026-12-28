package api

type SnapshotFileURLRequest struct {
	Path *string `json:"path,omitzero"`
}

type SnapshotFileURLResponse struct {
	OK        bool   `json:"ok"`
	Type      string `json:"type"`
	URL       string `json:"url"`
	Path      string `json:"path"`
	ExpiresAt string `json:"expiresAt"`
}

type SnapshotSummary struct {
	ID               string  `json:"id"`
	SandboxID        string  `json:"sandboxId"`
	Status           string  `json:"status"`        // completed
	Kind             *string `json:"kind,omitzero"` // base, incremental
	Generation       *int    `json:"generation"`
	ChainID          *string `json:"chainId,omitzero"`
	CreatedAt        string  `json:"createdAt"`
	CompletedAt      *string `json:"completedAt,omitzero"`
	SizeBytes        *int    `json:"sizeBytes"`
	FileCount        *int    `json:"fileCount"`
	ContentSizeBytes *int    `json:"contentSizeBytes,omitzero"`
	ContentFileCount *int    `json:"contentFileCount,omitzero"`
	Origin           string  `json:"origin,omitzero"` // captured, template
}

type SnapshotListResponse struct {
	OK        bool              `json:"ok"`
	Type      string            `json:"type"`
	Snapshots []SnapshotSummary `json:"snapshots"`
	PageInfo  PageInfo          `json:"pageInfo,omitzero"`
}

type SnapshotLatestResponse struct {
	OK       bool             `json:"ok"`
	Type     string           `json:"type"`
	Snapshot *SnapshotSummary `json:"snapshot"`
}

type SnapshotTreeEntry struct {
	Path string `json:"path"`
	Kind string `json:"kind"` // file, dir, symlink
	Size int    `json:"size,omitzero"`
}

type SnapshotTreeResponse struct {
	OK             bool                `json:"ok"`
	Type           string              `json:"type"`
	SnapshotID     string              `json:"snapshotId"`
	SandboxID      string              `json:"sandboxId"`
	Generation     int                 `json:"generation"`
	TreeAvailable  bool                `json:"treeAvailable"`
	Truncated      bool                `json:"truncated"`
	FileCount      int                 `json:"fileCount"`
	TotalSizeBytes int                 `json:"totalSizeBytes"`
	Entries        []SnapshotTreeEntry `json:"entries"`
	Reason         string              `json:"reason,omitzero"`
}

type SnapshotCompareSide struct {
	SnapshotID string `json:"snapshotId"`
	TakenAt    string `json:"takenAt"`
}

type SnapshotChange struct {
	Path         string `json:"path"`
	Kind         string `json:"kind"`   // file, symlink
	Status       string `json:"status"` // added, removed, modified
	Size         int    `json:"size,omitzero"`
	PreviousSize int    `json:"previousSize,omitzero"`
}

type SnapshotCompareResponseCounts struct {
	Added    int `json:"added"`
	Removed  int `json:"removed"`
	Modified int `json:"modified"`
}

type SnapshotCompareResponse struct {
	OK         bool                          `json:"ok"`
	Type       string                        `json:"type"`
	SnapshotID string                        `json:"snapshotId"`
	SandboxID  string                        `json:"sandboxId"`
	Older      *SnapshotCompareSide          `json:"older"`
	Newer      SnapshotCompareSide           `json:"newer"`
	Available  bool                          `json:"available"`
	Reason     string                        `json:"reason,omitzero"` // legacy_snapshot, volume_snapshot, inventory_too_large, inventory_unreadable, inventory_missing, nothing_to_compare
	Truncated  bool                          `json:"truncated"`
	Counts     SnapshotCompareResponseCounts `json:"counts"`
	Changes    []SnapshotChange              `json:"changes"`
}

type SnapshotChunk struct {
	SnapshotID string  `json:"snapshotId"`
	Generation int     `json:"generation"`
	ChunkIndex int     `json:"chunkIndex"`
	R2Key      string  `json:"r2Key"`
	SizeBytes  *int    `json:"sizeBytes"`
	Sha256     *string `json:"sha256"`
	SignedURL  string  `json:"signedUrl"`
}

type SnapshotDownloadResponseInventory struct {
	R2Key     string `json:"r2Key"`
	SignedURL string `json:"signedUrl"`
}

type SnapshotDownloadResponse struct {
	OK               bool                               `json:"ok"`
	Type             string                             `json:"type"`
	SnapshotID       string                             `json:"snapshotId"`
	SandboxID        string                             `json:"sandboxId"`
	Kind             string                             `json:"kind"` // base, incremental, legacy
	Generation       int                                `json:"generation"`
	ExpiresInSeconds int                                `json:"expiresInSeconds"`
	Reconstruct      string                             `json:"reconstruct"`
	Inventory        *SnapshotDownloadResponseInventory `json:"inventory,omitzero"`
	Chunks           []SnapshotChunk                    `json:"chunks"`
}

type DeletionOperationListResponse struct {
	OK         bool                `json:"ok"`
	Type       string              `json:"type"` // snapshot.deleting
	Operations []DeletionOperation `json:"operations"`
}

type ListSnapshotsParams struct {
	Limit  *int
	Cursor string
	Sort   string
}

type ListSandboxSnapshotsParams struct {
	Limit  *int
	Cursor string
	Sort   string
}

type DeleteSandboxSnapshotsParams struct {
	XASCIIConfirmDelete string
}

type DeleteSnapshotParams struct {
	XASCIIConfirmDelete string
}

type CompareSnapshotsParams struct {
	With string
}

type GetSnapshotFileParams struct {
	Path string
}

type DownloadSnapshotFileWithTicketParams struct {
	Ticket string
}

func (DownloadSnapshotFileWithTicketParams) String() string {
	return "[redacted DownloadSnapshotFileWithTicketParams]"
}
func (DownloadSnapshotFileWithTicketParams) GoString() string {
	return "[redacted DownloadSnapshotFileWithTicketParams]"
}
func (SnapshotDownloadResponse) String() string   { return "[redacted SnapshotDownloadResponse]" }
func (SnapshotDownloadResponse) GoString() string { return "[redacted SnapshotDownloadResponse]" }
func (SnapshotFileURLResponse) String() string    { return "[redacted SnapshotFileURLResponse]" }
func (SnapshotFileURLResponse) GoString() string  { return "[redacted SnapshotFileURLResponse]" }
