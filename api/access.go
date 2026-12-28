package api

type SSHKeyRequest struct {
	Key string `json:"key"`
}

type TerminalRequest struct {
	SessionID *string `json:"sessionId,omitzero"`
	Cols      *int    `json:"cols,omitzero"`
	Rows      *int    `json:"rows,omitzero"`
}

type DesktopRequest struct {
	PublicAccess *bool `json:"publicAccess,omitzero"`
}

type DesktopResponse struct {
	OK           bool    `json:"ok"`
	Type         string  `json:"type"`
	Success      bool    `json:"success,omitzero"`
	DesktopURL   *string `json:"desktopUrl,omitzero"`
	IP           *string `json:"ip,omitzero"`
	Mode         string  `json:"mode,omitzero"`
	Provisioning bool    `json:"provisioning,omitzero"`
	Message      string  `json:"message,omitzero"`
}

type BrowserRequest struct {
	ChromeProfileDir *string `json:"chromeProfileDir,omitzero"`
}

type BrowserResponse struct {
	OK         bool   `json:"ok"`
	Type       string `json:"type"`
	Success    bool   `json:"success"`
	BrowserURL string `json:"browserUrl"`
}

type HostPortResponse struct {
	OK          bool   `json:"ok"`
	Type        string `json:"type"`
	Success     bool   `json:"success,omitzero"`
	Port        int    `json:"port,omitzero"`
	URL         string `json:"url,omitzero"`
	IsProtected bool   `json:"isProtected,omitzero"`
	Access      string `json:"access,omitzero"` // private, public
	Localhost   bool   `json:"localhost,omitzero"`
}

type HostedPort struct {
	Port        int     `json:"port"`
	URL         *string `json:"url"`
	IsProtected bool    `json:"isProtected"`
	Access      string  `json:"access"` // private, public
	Localhost   bool    `json:"localhost"`
	Title       *string `json:"title"`
	CreatedAt   string  `json:"createdAt"`
}

type HostedPortListResponse struct {
	OK    bool         `json:"ok"`
	Type  string       `json:"type"`
	Ports []HostedPort `json:"ports"`
}

type UnhostPortResponse struct {
	OK      bool   `json:"ok"`
	Type    string `json:"type"`
	Success bool   `json:"success,omitzero"`
	Port    int    `json:"port"`
}

type NetworkPolicyResponseSandbox struct {
	ID    string  `json:"id,omitzero"`
	State *string `json:"state,omitzero"`
}

type NetworkPolicyResponseAccess struct {
	CanChange bool `json:"canChange,omitzero"`
	Managed   bool `json:"managed,omitzero"`
}

type NetworkPolicyResponse struct {
	OK      bool                         `json:"ok"`
	Type    string                       `json:"type"` // network.info, network.updated
	Network SandboxNetwork               `json:"network"`
	Sandbox NetworkPolicyResponseSandbox `json:"sandbox,omitzero"`
	Access  NetworkPolicyResponseAccess  `json:"access,omitzero"`
}

type CallerAddressResponse struct {
	OK      bool    `json:"ok"`
	Type    string  `json:"type"`
	Address *string `json:"address"`
}

type TerminalResponse struct {
	OK        bool   `json:"ok"`
	Type      string `json:"type"`
	SessionID string `json:"sessionId"`
	URL       string `json:"url"`
	Ticket    string `json:"ticket"`
	ExpiresAt string `json:"expiresAt"`
}

type SSHKeyResponseCaller struct {
	Address *string `json:"address,omitzero"`
	Listed  bool    `json:"listed,omitzero"`
}

type SSHKeyResponse struct {
	OK          bool                 `json:"ok"`
	Type        string               `json:"type"`
	Caller      SSHKeyResponseCaller `json:"caller,omitzero"`
	Success     bool                 `json:"success,omitzero"`
	MachineIP   *string              `json:"machineIp,omitzero"`
	SSHUser     string               `json:"sshUser,omitzero"`
	SSHEndpoint *string              `json:"sshEndpoint,omitzero"`
	HostKey     string               `json:"hostKey,omitzero"`
}

type DesktopParams struct {
	VNC   *int
	Theme string
}

type BrowserParams struct {
	Theme string
}

type GetNetworkPolicyParams struct {
	Include []string
}

type SetNetworkPolicyParams struct {
	Include []string
}

type SSHKeyParams struct {
	Include []string
}

func (BrowserResponse) String() string    { return "[redacted BrowserResponse]" }
func (BrowserResponse) GoString() string  { return "[redacted BrowserResponse]" }
func (DesktopResponse) String() string    { return "[redacted DesktopResponse]" }
func (DesktopResponse) GoString() string  { return "[redacted DesktopResponse]" }
func (TerminalResponse) String() string   { return "[redacted TerminalResponse]" }
func (TerminalResponse) GoString() string { return "[redacted TerminalResponse]" }
