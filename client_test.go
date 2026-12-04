package adscrawl

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testClient(t *testing.T, handler http.HandlerFunc) (*Client, *httptest.Server) {
	t.Helper()
	server := httptest.NewServer(handler)
	client, err := NewClient(Config{APIKey: "test-key", BaseURL: server.URL})
	if err != nil {
		server.Close()
		t.Fatal(err)
	}
	return client, server
}

func TestContentAndScreenshotRequests(t *testing.T) {
	image := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != "" || r.Method != http.MethodGet {
			t.Error("image download leaked authentication or used wrong method")
		}
		w.Write([]byte{137, 80, 78, 71, 13, 10, 26, 10, 0})
	}))
	defer image.Close()
	var calls int
	client, server := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != http.MethodPost || r.Header.Get("X-API-Key") != "test-key" {
			t.Errorf("unexpected request: %s %q", r.Method, r.Header.Get("X-API-Key"))
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if body["url"] != "https://www.adscrawl.net" {
			t.Errorf("URL missing: %#v", body)
		}
		if _, ok := body["proxy"]; ok {
			t.Errorf("unexpected proxy: %#v", body)
		}
		switch r.URL.Path {
		case "/html":
			switch body["contentMode"] {
			case "markdown":
				io.WriteString(w, "# AdsCrawl")
			case "json":
				io.WriteString(w, `{"title":"AdsCrawl","content":"<p>x</p>","textContent":"x","length":1}`)
			default:
				t.Errorf("unexpected mode: %#v", body["contentMode"])
			}
		case "/screenshot":
			json.NewEncoder(w).Encode(map[string]string{"screenshot": image.URL + "/page.png"})
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	})
	defer server.Close()
	client.httpClient.Transport = image.Client().Transport
	ctx := context.Background()
	content := ContentOptions{PageOptions: PageOptions{URL: "https://www.adscrawl.net"}}
	markdown, err := client.Markdown(ctx, content)
	if err != nil || markdown != "# AdsCrawl" {
		t.Fatalf("markdown=%q err=%v", markdown, err)
	}
	article, err := client.Article(ctx, content)
	if err != nil || article["title"] != "AdsCrawl" {
		t.Fatalf("article=%+v err=%v", article, err)
	}
	png, err := client.Screenshot(ctx, ScreenshotOptions{PageOptions: content.PageOptions})
	if err != nil || len(png) != 9 {
		t.Fatalf("png=%v err=%v", png, err)
	}
	if calls != 3 {
		t.Fatalf("calls=%d", calls)
	}
}

func TestRoutingAndCloudProxyValidation(t *testing.T) {
	client, server := testClient(t, func(http.ResponseWriter, *http.Request) { t.Error("unexpected network request") })
	defer server.Close()
	settings := BrowserSettings{Proxy: &Proxy{Server: "http://proxy.test:8080"}, CountryCode: "US"}
	_, err := client.Markdown(context.Background(), ContentOptions{PageOptions: PageOptions{BrowserSettings: settings, URL: "https://www.adscrawl.net"}})
	if err == nil || !strings.Contains(err.Error(), "cannot be combined") {
		t.Fatalf("routing error=%v", err)
	}
	_, err = client.CloudBrowsers.Launch(context.Background(), LaunchCloudBrowserOptions{})
	if err == nil || !strings.Contains(err.Error(), "launch was removed") {
		t.Fatalf("proxy error=%v", err)
	}
	_, err = client.CDP.Close(context.Background(), "..")
	if err == nil {
		t.Fatal("expected invalid ID")
	}
}

func TestCDPDiscoveryNoAPIKeyAndEncodedID(t *testing.T) {
	var session CDPSession
	client, server := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/cdp/sessions" {
			json.NewEncoder(w).Encode(session)
			return
		}
		if r.URL.EscapedPath() == "/cdp/sessions/session%2F1/json/version" {
			if r.Header.Get("X-API-Key") != "" {
				t.Error("API key sent to data-token endpoint")
			}
			if r.URL.Query().Get("token") != "secret-token" {
				t.Error("data token missing")
			}
			io.WriteString(w, `{"Browser":"Chrome/136","webSocketDebuggerUrl":"wss://example.test/devtools"}`)
			return
		}
		if r.URL.EscapedPath() == "/cdp/sessions/session%2F1" && r.Method == http.MethodDelete {
			io.WriteString(w, `{"ok":true}`)
			return
		}
		t.Errorf("unexpected path %s", r.URL.EscapedPath())
	})
	defer server.Close()
	session = CDPSession{SessionID: "session/1", ExpiresAt: "2026-09-21T12:00:00Z", CDPBaseURL: server.URL + "/cdp/sessions/session%2F1?token=secret-token"}
	created, err := client.CDP.Create(context.Background(), CreateSessionOptions{})
	if err != nil || created.SessionID != session.SessionID {
		t.Fatalf("create=%+v err=%v", created, err)
	}
	version, err := client.CDP.GetVersion(context.Background(), created)
	if err != nil || version.Browser != "Chrome/136" {
		t.Fatalf("version=%+v err=%v", version, err)
	}
	result, err := client.CDP.Close(context.Background(), session.SessionID)
	if err != nil || !result.OK {
		t.Fatalf("close=%+v err=%v", result, err)
	}
	created.CDPBaseURL = "https://other.test/cdp/sessions/session%2F1?token=secret-token"
	if _, err := client.CDP.GetVersion(context.Background(), created); err == nil {
		t.Fatal("accepted external token URL")
	}
}

func TestAPIErrorRedactsRequestAndResponseSecrets(t *testing.T) {
	client, server := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Trace-Id", "trace-test-key")
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, `{"error":"bad test-key password-secret","code":"BAD_REQUEST","id":"browser-1","password":"password-secret","url":"https://x.test/?token=token-secret"}`)
	})
	defer server.Close()
	_, err := client.Markdown(context.Background(), ContentOptions{PageOptions: PageOptions{URL: "https://example.com", BrowserSettings: BrowserSettings{Proxy: &Proxy{Server: "http://proxy.test:8080", Username: "user-secret", Password: "password-secret"}}}})
	var api *APIError
	if !errors.As(err, &api) {
		t.Fatalf("error=%v", err)
	}
	if api.Status != 400 || api.Code != "BAD_REQUEST" || api.ID != "browser-1" || api.TraceID != "trace-[REDACTED]" {
		t.Fatalf("metadata=%+v", api)
	}
	for _, value := range []string{api.Error(), api.TraceID, api.RequestID, toJSON(t, api.Body)} {
		for _, secret := range []string{"test-key", "password-secret", "token-secret"} {
			if strings.Contains(value, secret) {
				t.Fatalf("leaked %q in %q", secret, value)
			}
		}
	}
}

func toJSON(t *testing.T, value any) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestRedirectAndTimeout(t *testing.T) {
	client, server := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/html" {
			w.Header().Set("Location", "/wrong-origin")
			w.WriteHeader(http.StatusFound)
			return
		}
		t.Error("redirect was followed")
	})
	defer server.Close()
	_, err := client.Markdown(context.Background(), ContentOptions{PageOptions: PageOptions{URL: "https://www.adscrawl.net"}})
	var api *APIError
	if !errors.As(err, &api) || api.Status != http.StatusFound {
		t.Fatalf("redirect error=%v", err)
	}
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	_, err = client.Markdown(ctx, ContentOptions{PageOptions: PageOptions{URL: "https://www.adscrawl.net"}})
	var timeout *TimeoutError
	if !errors.As(err, &timeout) {
		t.Fatalf("timeout error=%v", err)
	}
}

func TestSPAAndCloudEndpoints(t *testing.T) {
	client, server := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/spa-extract/templates":
			io.WriteString(w, `{"templates":[{"id":"x","name":"X"}]}`)
		case "/spa-extract":
			var body map[string]any
			json.NewDecoder(r.Body).Decode(&body)
			if body["mode"] != "extract" {
				t.Errorf("mode=%v", body["mode"])
			}
			io.WriteString(w, `{"mode":"extract","page":{"url":"https://www.adscrawl.net","title":"AdsCrawl"},"data":{"title":"AdsCrawl"},"missingFields":[]}`)
		case "/cloud-browsers/browser-1/start":
			var body map[string]any
			json.NewDecoder(r.Body).Decode(&body)
			if len(body) != 0 {
				t.Errorf("expected saved-profile start: %#v", body)
			}
			io.WriteString(w, `{"ok":true,"id":"browser-1","source":"launch","deleteOnStop":false,"runtime":{"status":"running"}}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	})
	defer server.Close()
	ctx := context.Background()
	list, err := client.SPA.Templates(ctx)
	if err != nil || len(list.Templates) != 1 {
		t.Fatalf("templates=%+v err=%v", list, err)
	}
	result, err := client.SPA.Extract(ctx, SPAOptions{URL: "https://www.adscrawl.net", Fields: map[string]Field{"title": {Source: "dom", Selector: "h1", Value: "text"}}})
	if err != nil || result.Data["title"] != "AdsCrawl" {
		t.Fatalf("extract=%+v err=%v", result, err)
	}
	launched, err := client.CloudBrowsers.Start(ctx, "browser-1", StartCloudBrowserOptions{})
	if err != nil || launched.Runtime.Status != "running" {
		t.Fatalf("launch=%+v err=%v", launched, err)
	}
}
