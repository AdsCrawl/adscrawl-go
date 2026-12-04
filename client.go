package adscrawl

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://api.adscrawl.net"
	defaultTimeout = 160 * time.Second
	maxBodyBytes   = 64 << 20
)

type Config struct {
	APIKey  string
	BaseURL string
	Timeout time.Duration
	// HTTPClient is optional. Redirects are disabled even for a custom client.
	HTTPClient *http.Client
}

type Client struct {
	apiKey        string
	baseURL       string
	timeout       time.Duration
	httpClient    http.Client
	SPA           *SPAService
	CDP           *CDPService
	CloudBrowsers *CloudBrowsersService
}

// NewClient reads ADSCRAWL_API_KEY and ADSCRAWL_BASE_URL (or ADSCRAWL_API_URL)
// when their Config fields are empty. It does not perform a network request.
func NewClient(config Config) (*Client, error) {
	key := config.APIKey
	if key == "" {
		key = os.Getenv("ADSCRAWL_API_KEY")
	}
	if strings.TrimSpace(key) == "" {
		return nil, errors.New("set ADSCRAWL_API_KEY or Config.APIKey")
	}
	if strings.ContainsAny(key, "\r\n") {
		return nil, errors.New("API key must not contain line breaks")
	}
	base := config.BaseURL
	if base == "" {
		base = os.Getenv("ADSCRAWL_BASE_URL")
	}
	if base == "" {
		base = os.Getenv("ADSCRAWL_API_URL")
	}
	if base == "" {
		base = defaultBaseURL
	}
	u, err := url.Parse(base)
	if err != nil || u == nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("base URL must be an HTTP(S) URL without credentials, query, or fragment")
	}
	if config.Timeout < 0 {
		return nil, errors.New("timeout must be positive")
	}
	timeout := config.Timeout
	if timeout == 0 {
		timeout = defaultTimeout
	}
	httpClient := http.Client{}
	if config.HTTPClient != nil {
		httpClient = *config.HTTPClient
	}
	httpClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	c := &Client{apiKey: strings.TrimSpace(key), baseURL: strings.TrimRight(u.String(), "/"), timeout: timeout, httpClient: httpClient}
	c.SPA = &SPAService{client: c}
	c.CDP = &CDPService{client: c}
	c.CloudBrowsers = &CloudBrowsersService{client: c}
	return c, nil
}

func validateRouting(settings BrowserSettings) error {
	if settings.Proxy != nil && settings.CountryCode != "" {
		return errors.New("proxy and countryCode cannot be combined")
	}
	return nil
}

func validateID(id string) (string, error) {
	if strings.TrimSpace(id) == "" || id == "." || id == ".." {
		return "", errors.New("a non-empty resource id is required")
	}
	return url.PathEscape(id), nil
}

func (c *Client) request(ctx context.Context, method, path string, body any, timeout time.Duration, authenticate bool, extraSecrets ...string) ([]byte, error) {
	if ctx == nil {
		return nil, errors.New("context is required")
	}
	if timeout <= 0 {
		timeout = c.timeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var data []byte
	var err error
	secrets := append([]string{c.apiKey}, extraSecrets...)
	target := c.baseURL + path
	bodyLimit := int64(maxBodyBytes)
	var extraHeaders http.Header
	binary, binaryBody := body.(*binaryRequest)
	if binaryBody {
		data = binary.data
		extraHeaders = binary.headers
		if binary.absoluteURL != "" {
			target = binary.absoluteURL
		}
		if binary.limit > 0 {
			bodyLimit = binary.limit
		}
		for _, values := range extraHeaders {
			secrets = append(secrets, values...)
		}
	} else if body != nil {
		data, err = json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("encode AdsCrawl request: %w", err)
		}
		var payload any
		if json.Unmarshal(data, &payload) == nil {
			collectSecrets(payload, &secrets)
		}
	}
	var reader io.Reader
	if data != nil {
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return nil, fmt.Errorf("create AdsCrawl request: %w", err)
	}
	req.Header.Set("User-Agent", "adscrawl-go/0.2.0")
	req.Header.Set("Accept", "*/*")
	if authenticate {
		req.Header.Set("X-API-Key", c.apiKey)
	}
	if data != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for name, values := range extraHeaders {
		req.Header[name] = values
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, &TimeoutError{TimeoutMS: timeout.Milliseconds()}
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, &ConnectionError{}
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, bodyLimit+1))
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, &TimeoutError{TimeoutMS: timeout.Milliseconds()}
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, &ConnectionError{}
	}
	if int64(len(raw)) > bodyLimit {
		return nil, &ResponseError{Message: "AdsCrawl response exceeds the size limit."}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var payload any
		if json.Unmarshal(raw, &payload) != nil {
			payload = string(raw)
		}
		payload = redactValue(payload, secrets)
		message := fmt.Sprintf("AdsCrawl API returned HTTP %d", resp.StatusCode)
		apiError := &APIError{Status: resp.StatusCode, Body: payload}
		if object, ok := payload.(map[string]any); ok {
			if value, ok := object["error"].(string); ok {
				message = value
			}
			apiError.Code, _ = object["code"].(string)
			apiError.ID, _ = object["id"].(string)
			apiError.TraceID, _ = object["traceId"].(string)
		}
		if trace := resp.Header.Get("X-Trace-Id"); trace != "" {
			apiError.TraceID = redactString(trace, secrets)
		}
		apiError.RequestID = redactString(resp.Header.Get("X-Request-Id"), secrets)
		if len(message) > 2048 {
			message = message[:2048]
		}
		apiError.message = message
		return nil, apiError
	}
	return raw, nil
}

func requestJSON[T any](c *Client, ctx context.Context, method, path string, body any, timeout time.Duration, authenticate bool, validate func(map[string]any) bool, extraSecrets ...string) (T, error) {
	var zero T
	raw, err := c.request(ctx, method, path, body, timeout, authenticate, extraSecrets...)
	if err != nil {
		return zero, err
	}
	var object map[string]any
	if json.Unmarshal(raw, &object) != nil || object == nil {
		return zero, &ResponseError{Message: "AdsCrawl returned invalid or unexpected JSON."}
	}
	if validate != nil && !validate(object) {
		return zero, &ResponseError{Message: "AdsCrawl returned an unexpected JSON response shape."}
	}
	var value T
	if json.Unmarshal(raw, &value) != nil {
		return zero, &ResponseError{Message: "AdsCrawl returned an unexpected JSON response shape."}
	}
	return value, nil
}

func stringValue(object map[string]any, key string) bool { _, ok := object[key].(string); return ok }
func arrayValue(object map[string]any, key string) bool  { _, ok := object[key].([]any); return ok }
func objectValue(object map[string]any, key string) bool {
	_, ok := object[key].(map[string]any)
	return ok
}
func numberValue(object map[string]any, key string) bool { _, ok := object[key].(float64); return ok }
func okValue(object map[string]any) bool                 { value, ok := object["ok"].(bool); return ok && value }
func runtimeValue(object map[string]any) bool {
	runtime, ok := object["runtime"].(map[string]any)
	if !ok {
		return false
	}
	switch runtime["status"] {
	case "starting", "running", "stopping", "stopped":
		return true
	}
	return false
}
func sessionValue(object map[string]any) bool {
	return stringValue(object, "sessionId") && stringValue(object, "expiresAt") && stringValue(object, "cdpBaseUrl")
}

// HTML returns rendered HTML. Use JSON for extraction and Capture for multiple formats.
func (c *Client) HTML(ctx context.Context, options ContentOptions) (string, error) {
	if err := validateRouting(options.BrowserSettings); err != nil {
		return "", err
	}
	body := struct {
		ContentOptions
		ContentMode string `json:"contentMode"`
	}{options, "html"}
	raw, err := c.request(ctx, http.MethodPost, "/html", body, 0, true)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(string(raw)) == "" {
		return "", &ResponseError{Message: "AdsCrawl returned empty page content."}
	}
	return string(raw), nil
}

func (c *Client) Markdown(ctx context.Context, options ContentOptions) (string, error) {
	if err := validateRouting(options.BrowserSettings); err != nil {
		return "", err
	}
	body := struct {
		ContentOptions
		ContentMode string `json:"contentMode"`
	}{options, "markdown"}
	raw, err := c.request(ctx, http.MethodPost, "/html", body, 0, true)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(string(raw)) == "" {
		return "", &ResponseError{Message: "AdsCrawl returned empty page content."}
	}
	return string(raw), nil
}

// JSON returns the extracted object without assuming an article schema.
func (c *Client) JSON(ctx context.Context, options ContentOptions) (map[string]any, error) {
	if err := validateRouting(options.BrowserSettings); err != nil {
		return nil, err
	}
	body := struct {
		ContentOptions
		ContentMode string `json:"contentMode"`
	}{options, "json"}
	return requestJSON[map[string]any](c, ctx, http.MethodPost, "/html", body, 0, true, nil)
}

// Deprecated: use JSON. No fixed Article fields are guaranteed.
func (c *Client) Article(ctx context.Context, options ContentOptions) (Article, error) {
	return c.JSON(ctx, options)
}
func (c *Client) Capture(ctx context.Context, options CaptureOptions) (CaptureResult, error) {
	if len(options.Formats) == 0 {
		return CaptureResult{}, errors.New("capture requires a nonempty formats list")
	}
	if err := validateRouting(options.BrowserSettings); err != nil {
		return CaptureResult{}, err
	}
	return requestJSON[CaptureResult](c, ctx, http.MethodPost, "/html", options, 0, true, nil)
}
func (c *Client) ScreenshotURL(ctx context.Context, options ScreenshotOptions) (ScreenshotResult, error) {
	if err := validateRouting(options.BrowserSettings); err != nil {
		return ScreenshotResult{}, err
	}
	return requestJSON[ScreenshotResult](c, ctx, http.MethodPost, "/screenshot", options, 0, true, func(v map[string]any) bool { return stringValue(v, "screenshot") })
}
func (c *Client) Screenshot(ctx context.Context, options ScreenshotOptions) ([]byte, error) {
	result, err := c.ScreenshotURL(ctx, options)
	if err != nil {
		return nil, err
	}
	u, err := url.Parse(result.Screenshot)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return nil, &ResponseError{Message: "Invalid screenshot URL."}
	}
	raw, err := c.request(ctx, http.MethodGet, "", &binaryRequest{absoluteURL: result.Screenshot, limit: 8 << 20}, 0, false, result.Screenshot)
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(raw, []byte{137, 80, 78, 71, 13, 10, 26, 10}) {
		return nil, &ResponseError{Message: "AdsCrawl returned an invalid PNG screenshot."}
	}
	return raw, nil
}
func (c *Client) SimilarSites(ctx context.Context, options SimilarSitesOptions) (SimilarSitesResult, error) {
	if options.Limit < 0 || options.Limit > 20 {
		return SimilarSitesResult{}, errors.New("limit must be from 1 to 20, or zero for the default")
	}
	return requestJSON[SimilarSitesResult](c, ctx, http.MethodPost, "/similar-sites", options, 0, true, func(v map[string]any) bool { return objectValue(v, "target") && arrayValue(v, "candidates") })
}

type binaryRequest struct {
	data        []byte
	headers     http.Header
	absoluteURL string
	limit       int64
}
