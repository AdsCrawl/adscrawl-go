// Package adscrawl is the Go SDK for the AdsCrawl browser and extraction API.
// It uses only the Go standard library and never retries metered requests.
package adscrawl

// Proxy accepts either Server or Protocol, Host, and Port. Set Username and
// Password together when the proxy requires authentication.
type Proxy struct {
	Server   string `json:"server,omitempty"`
	Protocol string `json:"protocol,omitempty"`
	Host     string `json:"host,omitempty"`
	Port     any    `json:"port,omitempty"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}

type Fingerprint struct {
	WebRTC              string `json:"webRtc,omitempty"`
	WebGL               string `json:"webGl,omitempty"`
	WebGPU              string `json:"webGpu,omitempty"`
	WebGLImage          string `json:"webGlImage,omitempty"`
	Canvas              string `json:"canvas,omitempty"`
	AudioContext        string `json:"audioContext,omitempty"`
	ClientRects         string `json:"clientRects,omitempty"`
	SpeechVoices        string `json:"speechVoices,omitempty"`
	Fonts               string `json:"fonts,omitempty"`
	Hardware            string `json:"hardware,omitempty"`
	HardwareConcurrency int    `json:"hardwareConcurrency,omitempty"`
	DeviceMemory        int    `json:"deviceMemory,omitempty"`
	DoNotTrack          string `json:"doNotTrack,omitempty"`
}

type Viewport struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

type Geolocation struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// Cookie mirrors the API's browser cookie format. Optional boolean-like
// fields use any because the API also accepts string and numeric values.
type Cookie struct {
	Name           string  `json:"name"`
	Value          string  `json:"value"`
	Domain         string  `json:"domain"`
	Path           string  `json:"path,omitempty"`
	Secure         any     `json:"secure,omitempty"`
	HTTPOnly       any     `json:"httpOnly,omitempty"`
	HostOnly       any     `json:"hostOnly,omitempty"`
	SameSite       string  `json:"sameSite,omitempty"`
	Session        any     `json:"session,omitempty"`
	ExpirationDate float64 `json:"expirationDate,omitempty"`
	Expires        float64 `json:"expires,omitempty"`
	Expiry         float64 `json:"expiry,omitempty"`
}

// BrowserSettings are shared by page tasks, SPA extraction and CDP sessions.
// Proxy and CountryCode are mutually exclusive.
type BrowserSettings struct {
	Proxy         *Proxy       `json:"proxy,omitempty"`
	CountryCode   string       `json:"countryCode,omitempty"`
	Viewport      *Viewport    `json:"viewport,omitempty"`
	Locale        string       `json:"locale,omitempty"`
	TimezoneID    string       `json:"timezoneId,omitempty"`
	Geolocation   *Geolocation `json:"geolocation,omitempty"`
	UserAgent     string       `json:"userAgent,omitempty"`
	UserAgentMode string       `json:"userAgentMode,omitempty"`
	UserAgentOS   string       `json:"userAgentOs,omitempty"`
	Fingerprint   *Fingerprint `json:"fingerprint,omitempty"`
	Cookies       []Cookie     `json:"cookies,omitempty"`
}

type PageOptions struct {
	BrowserSettings
	URL       string `json:"url"`
	WaitUntil string `json:"waitUntil,omitempty"`
	// TimeoutMS is the remote browser task timeout, separate from the HTTP deadline.
	TimeoutMS int `json:"timeoutMs,omitempty"`
	Timeout   int `json:"timeout,omitempty"`
}

type ContentOptions struct {
	PageOptions
	Selector        string `json:"selector,omitempty"`
	ExtractionMode  string `json:"extractionMode,omitempty"`
	OnlyMainContent *bool  `json:"onlyMainContent,omitempty"`
	MaxAge          *int64 `json:"maxAge,omitempty"`
	StoreInCache    *bool  `json:"storeInCache,omitempty"`
}

type ScreenshotOptions struct {
	PageOptions
	FullPage *bool  `json:"fullPage,omitempty"`
	Selector string `json:"selector,omitempty"`
}

// Article is a deprecated alias: JSON fields depend on the page and extraction instructions.
type Article = map[string]any

type JSONExtractionFormat struct {
	Type   string         `json:"type"`
	Prompt string         `json:"prompt,omitempty"`
	Schema map[string]any `json:"schema,omitempty"`
}
type CaptureOptions struct {
	ContentOptions
	Formats  []any `json:"formats"`
	FullPage *bool `json:"fullPage,omitempty"`
}
type CaptureResult struct {
	HTML       string         `json:"html,omitempty"`
	Markdown   string         `json:"markdown,omitempty"`
	JSON       map[string]any `json:"json,omitempty"`
	Screenshot string         `json:"screenshot,omitempty"`
}
type ScreenshotResult struct {
	Screenshot string `json:"screenshot"`
}

type WaitFor struct {
	Selector  string `json:"selector,omitempty"`
	Text      string `json:"text,omitempty"`
	TimeoutMS int    `json:"timeoutMs,omitempty"`
}

type Action struct {
	Type         string `json:"type"`
	Milliseconds int    `json:"milliseconds,omitempty"`
	Selector     string `json:"selector,omitempty"`
	TimeoutMS    int    `json:"timeoutMs,omitempty"`
	Value        string `json:"value,omitempty"`
	Key          string `json:"key,omitempty"`
	X            int    `json:"x,omitempty"`
	Y            int    `json:"y,omitempty"`
}

type Field struct {
	Source      string `json:"source"`
	Selector    string `json:"selector,omitempty"`
	Value       string `json:"value,omitempty"`
	Attribute   string `json:"attribute,omitempty"`
	Multiple    bool   `json:"multiple,omitempty"`
	URLIncludes string `json:"urlIncludes,omitempty"`
	Path        string `json:"path,omitempty"`
	Parse       string `json:"parse,omitempty"`
	Regex       string `json:"regex,omitempty"`
	Required    bool   `json:"required,omitempty"`
}

type SPAOptions struct {
	BrowserSettings
	URL        string           `json:"url,omitempty"`
	Keyword    string           `json:"keyword,omitempty"`
	Template   string           `json:"template,omitempty"`
	Parameters map[string]any   `json:"parameters,omitempty"`
	WaitUntil  string           `json:"waitUntil,omitempty"`
	WaitFor    *WaitFor         `json:"waitFor,omitempty"`
	Actions    []Action         `json:"actions,omitempty"`
	Fields     map[string]Field `json:"fields,omitempty"`
	Schema     any              `json:"schema,omitempty"`
	TimeoutMS  int              `json:"timeoutMs,omitempty"`
}

type PageInfo struct {
	URL   string `json:"url"`
	Title string `json:"title"`
}

type ExtractionResult struct {
	Mode          string         `json:"mode"`
	Page          PageInfo       `json:"page"`
	Data          map[string]any `json:"data"`
	MissingFields []string       `json:"missingFields"`
	Source        string         `json:"source,omitempty"`
	Cached        bool           `json:"cached,omitempty"`
	Stale         bool           `json:"stale,omitempty"`
	CollectedAt   string         `json:"collectedAt,omitempty"`
	Attempts      int            `json:"attempts,omitempty"`
}

type InspectionResult struct {
	Mode          string         `json:"mode"`
	Page          PageInfo       `json:"page"`
	Candidates    map[string]any `json:"candidates"`
	SuggestedPlan map[string]any `json:"suggestedPlan"`
}

type ExtractionTemplate struct {
	ID           string         `json:"id"`
	Name         string         `json:"name"`
	Description  string         `json:"description"`
	URLPattern   string         `json:"urlPattern"`
	ExampleURL   string         `json:"exampleUrl"`
	Version      int            `json:"version"`
	UpdatedAt    string         `json:"updatedAt"`
	OutputFields []string       `json:"outputFields"`
	WaitUntil    string         `json:"waitUntil,omitempty"`
	Input        map[string]any `json:"input,omitempty"`
	Catalog      map[string]any `json:"catalog,omitempty"`
}

type TemplateList struct {
	Templates []ExtractionTemplate `json:"templates"`
}

type CreateSessionOptions struct {
	IdleTimeoutMS   int              `json:"idleTimeoutMs,omitempty"`
	MaxSessionMS    int              `json:"maxSessionMs,omitempty"`
	BrowserSettings *BrowserSettings `json:"browserSettings,omitempty"`
}

type CDPSession struct {
	SessionID string `json:"sessionId"`
	ExpiresAt string `json:"expiresAt"`
	// CDPBaseURL contains a token. Do not log it.
	CDPBaseURL string `json:"cdpBaseUrl"`
}

type SessionList struct {
	OK   bool         `json:"ok"`
	Data []CDPSession `json:"data"`
}

type CDPVersion struct {
	Browser              string `json:"Browser"`
	ProtocolVersion      string `json:"Protocol-Version"`
	UserAgent            string `json:"User-Agent"`
	V8Version            string `json:"V8-Version"`
	WebKitVersion        string `json:"WebKit-Version"`
	WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
}

type LiveToken struct {
	OK         bool   `json:"ok"`
	ControlURL string `json:"controlUrl"` // Single-use secret; do not log.
	ExpiresAt  int64  `json:"expiresAt"`
}

type OKResult struct {
	OK bool `json:"ok"`
}

type CloudRuntime struct {
	IdleExpiresAt string  `json:"idleExpiresAt,omitempty"`
	RuntimeKind   string  `json:"runtimeKind,omitempty"`
	Status        string  `json:"status"`
	SessionID     string  `json:"sessionId,omitempty"`
	ExpiresAt     string  `json:"expiresAt,omitempty"`
	ConnectURL    string  `json:"connectUrl,omitempty"` // Contains a secret; do not log.
	CDPBaseURL    *string `json:"cdpBaseUrl,omitempty"` // Contains a secret; do not log.
}

type CloudBrowser struct {
	ID                 string           `json:"id"`
	Source             string           `json:"source"`
	DeleteOnStop       bool             `json:"deleteOnStop"`
	Remark             string           `json:"remark"`
	BrowserSettings    *BrowserSettings `json:"browserSettings,omitempty"`
	ProxyDisplayIP     *string          `json:"proxyDisplayIp"`
	ProxyDisplayRegion *string          `json:"proxyDisplayRegion"`
	LastOpenedAt       *string          `json:"lastOpenedAt"`
	UpdatedAt          string           `json:"updatedAt"`
	Runtime            CloudRuntime     `json:"runtime"`
	TraceID            string           `json:"traceId,omitempty"`
	Deleted            bool             `json:"deleted,omitempty"`
}

type Pagination struct {
	Page       int `json:"page"`
	PageSize   int `json:"pageSize"`
	Total      int `json:"total"`
	TotalPages int `json:"totalPages"`
}

type CloudBrowserList struct {
	OK           bool           `json:"ok"`
	Data         []CloudBrowser `json:"data"`
	Pagination   Pagination     `json:"pagination"`
	Limit        int            `json:"limit"`
	RunningLimit int            `json:"runningLimit"`
	RunningCount int            `json:"runningCount"`
	TraceID      string         `json:"traceId,omitempty"`
}

type ListCloudBrowsersOptions struct {
	Page     int
	PageSize int
	Remark   string
	Status   string
	Region   string
	IDs      []string
}

type CreateCloudBrowserOptions struct {
	Remark          string           `json:"remark,omitempty"`
	BrowserSettings *BrowserSettings `json:"browserSettings,omitempty"`
}

type CreatedCloudBrowser struct {
	OK      bool   `json:"ok"`
	ID      string `json:"id"`
	TraceID string `json:"traceId,omitempty"`
}

type StartCloudBrowserOptions struct {
	IncludeCDP *bool  `json:"includeCdp,omitempty"`
	APIKeyID   string `json:"apiKeyId,omitempty"`
	// Deprecated: save these in browserSettings using Create or Update. Start rejects them.
	Proxy       *Proxy       `json:"-"`
	Cookies     []Cookie     `json:"-"`
	Fingerprint *Fingerprint `json:"-"`
}

type CloudTab struct {
	URL    string `json:"url"`
	Active bool   `json:"active,omitempty"`
}

// LaunchCloudBrowserOptions.Tabs accepts URL strings or CloudTab values.
type LaunchCloudBrowserOptions struct {
	StartCloudBrowserOptions
	Tabs []any `json:"tabs,omitempty"`
}

type CloudBrowserRunResult struct {
	CDPErrorCode string       `json:"cdpErrorCode,omitempty"`
	OK           bool         `json:"ok"`
	Runtime      CloudRuntime `json:"runtime"`
	Source       string       `json:"source,omitempty"`
	DeleteOnStop bool         `json:"deleteOnStop,omitempty"`
	Deleted      bool         `json:"deleted,omitempty"`
	TraceID      string       `json:"traceId,omitempty"`
}

type LaunchedCloudBrowser struct {
	CloudBrowserRunResult
	ID string `json:"id"`
}

type CloudAccount struct {
	DomainName string  `json:"domainName"`
	Username   string  `json:"username"`
	Password   *string `json:"password,omitempty"`
}

// BrowserSettings replaces editable settings. Accounts=nil preserves; a pointer to [] clears.
type UpdateCloudBrowserOptions struct {
	Remark          *string          `json:"remark,omitempty"`
	BrowserSettings *BrowserSettings `json:"browserSettings,omitempty"`
	Accounts        *[]CloudAccount  `json:"accounts,omitempty"`
}
type CloudCDPEndpoint struct {
	OK                   bool   `json:"ok"`
	WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
}

// Obtain via AdsCrawl.getFileLease on the root CDP connection and keep that connection open.
type CloudFileLease struct {
	CDPToken     string
	ConnectionID string
	LeaseID      string
}
type CloudUploadedFile struct {
	FileID string `json:"fileId"`
	Name   string `json:"name"`
	Size   int64  `json:"size"`
}
type CloudDownload struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	Status string `json:"status"`
}
type CloudDownloads struct {
	Downloads []CloudDownload `json:"downloads"`
}
type SimilarSitesOptions struct {
	URL         string `json:"url"`
	Limit       int    `json:"limit,omitempty"`
	CountryCode string `json:"countryCode,omitempty"`
	TimeoutMS   int    `json:"timeoutMs,omitempty"`
}
type SimilarSite struct {
	URL           string         `json:"url"`
	BrandName     *string        `json:"brandName,omitempty"`
	MonthlyVisits *float64       `json:"monthlyVisits,omitempty"`
	Score         float64        `json:"score"`
	Metadata      map[string]any `json:"metadata,omitempty"`
}
type SimilarSitesResult struct {
	Target     map[string]any `json:"target"`
	Candidates []SimilarSite  `json:"candidates"`
}
