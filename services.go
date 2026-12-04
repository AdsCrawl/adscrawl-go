package adscrawl

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type SPAService struct{ client *Client }

func (s *SPAService) Templates(ctx context.Context) (TemplateList, error) {
	return requestJSON[TemplateList](s.client, ctx, http.MethodGet, "/spa-extract/templates", nil, 0, true, func(v map[string]any) bool {
		items, ok := v["templates"].([]any)
		if !ok {
			return false
		}
		for _, item := range items {
			row, ok := item.(map[string]any)
			if !ok || !stringValue(row, "id") || !stringValue(row, "name") {
				return false
			}
		}
		return true
	})
}

func (s *SPAService) Extract(ctx context.Context, options SPAOptions) (ExtractionResult, error) {
	if err := validateRouting(options.BrowserSettings); err != nil {
		return ExtractionResult{}, err
	}
	body := struct {
		SPAOptions
		Mode string `json:"mode"`
	}{options, "extract"}
	return requestJSON[ExtractionResult](s.client, ctx, http.MethodPost, "/spa-extract", body, 0, true, func(v map[string]any) bool {
		page, ok := v["page"].(map[string]any)
		return ok && v["mode"] == "extract" && stringValue(page, "url") && stringValue(page, "title") && objectValue(v, "data") && arrayValue(v, "missingFields")
	})
}

func (s *SPAService) Inspect(ctx context.Context, options SPAOptions) (InspectionResult, error) {
	if err := validateRouting(options.BrowserSettings); err != nil {
		return InspectionResult{}, err
	}
	body := struct {
		SPAOptions
		Mode string `json:"mode"`
	}{options, "inspect"}
	return requestJSON[InspectionResult](s.client, ctx, http.MethodPost, "/spa-extract", body, 0, true, func(v map[string]any) bool {
		page, ok := v["page"].(map[string]any)
		return ok && v["mode"] == "inspect" && stringValue(page, "url") && stringValue(page, "title") && objectValue(v, "candidates") && objectValue(v, "suggestedPlan")
	})
}

type CDPService struct{ client *Client }

func (s *CDPService) Create(ctx context.Context, options CreateSessionOptions) (CDPSession, error) {
	if options.BrowserSettings != nil {
		if err := validateRouting(*options.BrowserSettings); err != nil {
			return CDPSession{}, err
		}
	}
	return requestJSON[CDPSession](s.client, ctx, http.MethodPost, "/cdp/sessions", options, 0, true, sessionValue)
}

func (s *CDPService) List(ctx context.Context) (SessionList, error) {
	return requestJSON[SessionList](s.client, ctx, http.MethodGet, "/cdp/sessions", nil, 0, true, func(v map[string]any) bool {
		items, ok := v["data"].([]any)
		if !ok || !okValue(v) {
			return false
		}
		for _, item := range items {
			row, ok := item.(map[string]any)
			if !ok || !sessionValue(row) {
				return false
			}
		}
		return true
	})
}

func (s *CDPService) Close(ctx context.Context, sessionID string) (OKResult, error) {
	id, err := validateID(sessionID)
	if err != nil {
		return OKResult{}, err
	}
	return requestJSON[OKResult](s.client, ctx, http.MethodDelete, "/cdp/sessions/"+id, nil, 0, true, okValue)
}

// GetVersion discovers the WebSocket endpoint using the session's data token.
// It validates the token URL and deliberately omits the API key.
func (s *CDPService) GetVersion(ctx context.Context, session CDPSession) (CDPVersion, error) {
	id, err := validateID(session.SessionID)
	if err != nil {
		return CDPVersion{}, err
	}
	got, err := url.Parse(session.CDPBaseURL)
	if err != nil {
		return CDPVersion{}, errors.New("session must contain a valid cdpBaseUrl")
	}
	want, _ := url.Parse(s.client.baseURL + "/cdp/sessions/" + id)
	token := got.Query().Get("token")
	if got.Scheme != want.Scheme || got.Host != want.Host || strings.TrimSuffix(got.Path, "/") != want.Path || got.User != nil || token == "" || got.Fragment != "" {
		return CDPVersion{}, errors.New("cdpBaseUrl must belong to this API origin and session and include a data token")
	}
	query := url.Values{"token": {token}}.Encode()
	return requestJSON[CDPVersion](s.client, ctx, http.MethodGet, "/cdp/sessions/"+id+"/json/version?"+query, nil, 0, false, func(v map[string]any) bool {
		return stringValue(v, "Browser") && stringValue(v, "webSocketDebuggerUrl")
	}, token)
}

func (s *CDPService) LiveToken(ctx context.Context, sessionID string) (LiveToken, error) {
	if _, err := validateID(sessionID); err != nil {
		return LiveToken{}, err
	}
	return requestJSON[LiveToken](s.client, ctx, http.MethodPost, "/cdp/live-token", map[string]string{"sessionId": sessionID}, 0, true, func(v map[string]any) bool {
		return okValue(v) && stringValue(v, "controlUrl") && numberValue(v, "expiresAt")
	})
}

type CloudBrowsersService struct{ client *Client }

func (s *CloudBrowsersService) List(ctx context.Context, options ListCloudBrowsersOptions) (CloudBrowserList, error) {
	query := url.Values{}
	if options.Page != 0 {
		query.Set("page", strconv.Itoa(options.Page))
	}
	if options.PageSize != 0 {
		query.Set("pageSize", strconv.Itoa(options.PageSize))
	}
	for key, value := range map[string]string{"remark": options.Remark, "status": options.Status, "region": options.Region} {
		if value != "" {
			query.Set(key, value)
		}
	}
	for _, id := range options.IDs {
		query.Add("id", id)
	}
	path := "/cloud-browsers"
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	return requestJSON[CloudBrowserList](s.client, ctx, http.MethodGet, path, nil, 0, true, func(v map[string]any) bool {
		items, ok := v["data"].([]any)
		if !ok || !okValue(v) || !objectValue(v, "pagination") || !numberValue(v, "limit") || !numberValue(v, "runningLimit") || !numberValue(v, "runningCount") {
			return false
		}
		for _, item := range items {
			row, ok := item.(map[string]any)
			if !ok || !stringValue(row, "id") || !runtimeValue(row) {
				return false
			}
		}
		return true
	})
}

func (s *CloudBrowsersService) Create(ctx context.Context, options CreateCloudBrowserOptions) (CreatedCloudBrowser, error) {
	if options.BrowserSettings != nil {
		if err := validateRouting(*options.BrowserSettings); err != nil {
			return CreatedCloudBrowser{}, err
		}
	}
	return requestJSON[CreatedCloudBrowser](s.client, ctx, http.MethodPost, "/cloud-browsers", options, 0, true, func(v map[string]any) bool { return okValue(v) && stringValue(v, "id") })
}

func (s *CloudBrowsersService) Get(ctx context.Context, browserID string) (CloudBrowser, error) {
	id, err := validateID(browserID)
	if err != nil {
		return CloudBrowser{}, err
	}
	return requestJSON[CloudBrowser](s.client, ctx, http.MethodGet, "/cloud-browsers/"+id, nil, 0, true, func(v map[string]any) bool {
		return stringValue(v, "id") && runtimeValue(v)
	})
}

func (s *CloudBrowsersService) Start(ctx context.Context, browserID string, options StartCloudBrowserOptions) (CloudBrowserRunResult, error) {
	id, err := validateID(browserID)
	if err != nil {
		return CloudBrowserRunResult{}, err
	}
	if options.Proxy != nil || options.Cookies != nil || options.Fingerprint != nil {
		return CloudBrowserRunResult{}, errors.New("save proxy, cookies and fingerprint in browserSettings using Create/Update before Start")
	}
	return requestJSON[CloudBrowserRunResult](s.client, ctx, http.MethodPost, "/cloud-browsers/"+id+"/start", options, 0, true, func(v map[string]any) bool { return okValue(v) && runtimeValue(v) })
}

func (s *CloudBrowsersService) Stop(ctx context.Context, browserID string) (CloudBrowserRunResult, error) {
	id, err := validateID(browserID)
	if err != nil {
		return CloudBrowserRunResult{}, err
	}
	return requestJSON[CloudBrowserRunResult](s.client, ctx, http.MethodPost, "/cloud-browsers/"+id+"/stop", nil, 0, true, func(v map[string]any) bool { return okValue(v) && runtimeValue(v) })
}

// Deprecated: the launch endpoint was removed. Use Create, then Start.
func (s *CloudBrowsersService) Launch(ctx context.Context, options LaunchCloudBrowserOptions) (LaunchedCloudBrowser, error) {
	return LaunchedCloudBrowser{}, errors.New("cloud browser launch was removed (CLOUD_BROWSER_LAUNCH_REMOVED); use Create, then Start")
}
func (s *CloudBrowsersService) Update(ctx context.Context, browserID string, options UpdateCloudBrowserOptions) (OKResult, error) {
	id, err := validateID(browserID)
	if err != nil {
		return OKResult{}, err
	}
	if options.BrowserSettings != nil {
		if err := validateRouting(*options.BrowserSettings); err != nil {
			return OKResult{}, err
		}
	}
	return requestJSON[OKResult](s.client, ctx, http.MethodPatch, "/cloud-browsers/"+id, options, 0, true, okValue)
}
func (s *CloudBrowsersService) Delete(ctx context.Context, browserID string) (OKResult, error) {
	id, err := validateID(browserID)
	if err != nil {
		return OKResult{}, err
	}
	return requestJSON[OKResult](s.client, ctx, http.MethodDelete, "/cloud-browsers/"+id, nil, 0, true, okValue)
}
