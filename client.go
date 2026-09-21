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
	defaultTimeout = 90 * time.Second
	launchTimeout  = 195 * time.Second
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
	customTimeout bool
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
	c := &Client{apiKey: strings.TrimSpace(key), baseURL: strings.TrimRight(u.String(), "/"), timeout: timeout, customTimeout: config.Timeout != 0, httpClient: httpClient}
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
	if body != nil {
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
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return nil, fmt.Errorf("create AdsCrawl request: %w", err)
	}
	req.Header.Set("User-Agent", "adscrawl-go/0.1.0")
	req.Header.Set("Accept", "*/*")
	if authenticate {
		req.Header.Set("X-API-Key", c.apiKey)
	}
	if data != nil {
		req.Header.Set("Content-Type", "application/json")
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
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes+1))
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, &TimeoutError{TimeoutMS: timeout.Milliseconds()}
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, &ConnectionError{}
	}
	if len(raw) > maxBodyBytes {
		return nil, &ResponseError{Message: "AdsCrawl response exceeds the 64 MiB safety limit."}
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

// HTML returns rendered HTML. The API's JSON article mode is exposed by Article.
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

func (c *Client) Article(ctx context.Context, options ContentOptions) (Article, error) {
	if err := validateRouting(options.BrowserSettings); err != nil {
		return Article{}, err
	}
	body := struct {
		ContentOptions
		ContentMode string `json:"contentMode"`
	}{options, "json"}
	return requestJSON[Article](c, ctx, http.MethodPost, "/html", body, 0, true, func(v map[string]any) bool {
		return stringValue(v, "title") && stringValue(v, "content") && stringValue(v, "textContent") && numberValue(v, "length")
	})
}

func (c *Client) Screenshot(ctx context.Context, options ScreenshotOptions) ([]byte, error) {
	if err := validateRouting(options.BrowserSettings); err != nil {
		return nil, err
	}
	raw, err := c.request(ctx, http.MethodPost, "/screenshot", options, 0, true)
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(raw, []byte{137, 80, 78, 71, 13, 10, 26, 10}) {
		return nil, &ResponseError{Message: "AdsCrawl returned an invalid PNG screenshot."}
	}
	return raw, nil
}
