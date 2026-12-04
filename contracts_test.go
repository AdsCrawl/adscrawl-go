package adscrawl

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestCurrentContentContracts(t *testing.T) {
	client, server := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		if r.URL.Path == "/similar-sites" {
			if body["limit"] != float64(20) {
				t.Error("missing limit")
			}
			items := make([]map[string]any, 20)
			for i := range items {
				items[i] = map[string]any{"url": "https://github.com/AdsCrawl/skills?tab=readme#install", "score": 85}
			}
			json.NewEncoder(w).Encode(map[string]any{"target": map[string]any{}, "candidates": items})
			return
		}
		if _, ok := body["formats"]; ok {
			if _, exists := body["contentMode"]; exists {
				t.Error("formats conflicts with contentMode")
			}
			if body["fullPage"] != false || body["storeInCache"] != false || body["maxAge"] != float64(0) {
				t.Error("explicit zero/false options lost")
			}
			io.WriteString(w, `{"json":{"products":[{"name":"Example"}]},"markdown":"# Example"}`)
		} else {
			io.WriteString(w, `{"products":[{"name":"Example"}]}`)
		}
	})
	defer server.Close()
	ctx := context.Background()
	content := ContentOptions{PageOptions: PageOptions{URL: "https://example.com"}}
	value, err := client.JSON(ctx, content)
	if err != nil || value["products"] == nil {
		t.Fatalf("json=%v err=%v", value, err)
	}
	no, zero := false, int64(0)
	content.StoreInCache, content.MaxAge = &no, &zero
	result, err := client.Capture(ctx, CaptureOptions{ContentOptions: content, Formats: []any{"markdown", JSONExtractionFormat{Type: "json", Prompt: "Extract products"}}, FullPage: &no})
	if err != nil || result.JSON["products"] == nil || result.Markdown != "# Example" {
		t.Fatalf("capture=%v err=%v", result, err)
	}
	sites, err := client.SimilarSites(ctx, SimilarSitesOptions{URL: "https://example.com", Limit: 20})
	if err != nil || len(sites.Candidates) != 20 || !strings.Contains(sites.Candidates[0].URL, "?tab=readme#install") {
		t.Fatalf("sites=%v err=%v", sites, err)
	}
}

func TestCurrentCloudContractsAndFiles(t *testing.T) {
	lease := CloudFileLease{CDPToken: "secret", ConnectionID: strings.Repeat("a", 32), LeaseID: strings.Repeat("b", 32)}
	client, server := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.EscapedPath()
		if r.Header.Get("X-API-Key") != "test-key" {
			t.Error("missing API authentication")
		}
		switch {
		case path == "/cloud-browsers":
			q := r.URL.Query()
			if len(q["id"]) != 2 || q.Get("remark") != "A B" || q.Get("status") != "stopped" || q.Get("region") != "US" {
				t.Error("lost list filters")
			}
			io.WriteString(w, `{"ok":true,"data":[{"id":"p","runtime":{"status":"stopped"}}],"pagination":{},"limit":10,"runningLimit":2,"runningCount":0}`)
		case path == "/cloud-browsers/p" && r.Method == "GET":
			io.WriteString(w, `{"id":"p","runtime":{"status":"stopped"}}`)
		case strings.HasSuffix(path, "/start"):
			body, _ := io.ReadAll(r.Body)
			if string(body) != "{}" {
				t.Errorf("start=%s", body)
			}
			io.WriteString(w, `{"ok":true,"runtime":{"status":"running","cdpBaseUrl":null,"connectUrl":"https://app.example/live"},"cdpErrorCode":"CLOUD_CDP_UNAVAILABLE"}`)
		case strings.HasSuffix(path, "/stop"):
			w.WriteHeader(202)
			io.WriteString(w, `{"ok":true,"runtime":{"status":"stopping"}}`)
		case strings.HasSuffix(path, "/cdp-endpoint"):
			io.WriteString(w, `{"ok":true,"webSocketDebuggerUrl":"wss://example/cdp?cdpToken=secret"}`)
		case strings.HasSuffix(path, "/files"):
			if r.Header.Get("X-Cloud-CDP-Lease") != lease.LeaseID || r.Header.Get("X-Cloud-File-Name") != "report%20Q3.pdf" || r.ContentLength != 0 {
				t.Error("invalid empty upload headers")
			}
			io.WriteString(w, `{"fileId":"f","name":"report Q3.pdf","size":0}`)
		case strings.HasSuffix(path, "/downloads"):
			if r.Header.Get("X-Cloud-CDP-Connection") != lease.ConnectionID {
				t.Error("missing connection")
			}
			io.WriteString(w, `{"downloads":[]}`)
		case strings.HasSuffix(path, "/downloads/f%2F1/content"):
			io.WriteString(w, "download")
		case r.Method == "PATCH" || r.Method == "DELETE":
			io.WriteString(w, `{"ok":true}`)
		default:
			t.Errorf("unexpected request %s %s", r.Method, path)
		}
	})
	defer server.Close()
	ctx := context.Background()
	list, err := client.CloudBrowsers.List(ctx, ListCloudBrowsersOptions{IDs: []string{"a", "b"}, Remark: "A B", Status: "stopped", Region: "US"})
	if err != nil || len(list.Data) != 1 {
		t.Fatalf("list=%v err=%v", list, err)
	}
	if _, err := client.CloudBrowsers.Get(ctx, "p"); err != nil {
		t.Fatal(err)
	}
	run, err := client.CloudBrowsers.Start(ctx, "p", StartCloudBrowserOptions{})
	if err != nil || run.Runtime.CDPBaseURL != nil || run.CDPErrorCode != "CLOUD_CDP_UNAVAILABLE" {
		t.Fatalf("start=%v err=%v", run, err)
	}
	accounts := []CloudAccount{}
	if _, err := client.CloudBrowsers.Update(ctx, "p", UpdateCloudBrowserOptions{Accounts: &accounts}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.CloudBrowsers.Delete(ctx, "p"); err != nil {
		t.Fatal(err)
	}
	if _, err := client.CloudBrowsers.CDPEndpoint(ctx, "p", "s"); err != nil {
		t.Fatal(err)
	}
	if _, err := client.CloudBrowsers.UploadFile(ctx, "p", "s", lease, "report Q3.pdf", []byte{}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.CloudBrowsers.ListDownloads(ctx, "p", "s", lease); err != nil {
		t.Fatal(err)
	}
	data, err := client.CloudBrowsers.DownloadFile(ctx, "p", "s", "f/1", lease)
	if err != nil || string(data) != "download" {
		t.Fatalf("download=%q err=%v", data, err)
	}
	stop, err := client.CloudBrowsers.Stop(ctx, "p")
	if err != nil || stop.Runtime.Status != "stopping" {
		t.Fatalf("stop=%v err=%v", stop, err)
	}
	if _, err := client.CloudBrowsers.UploadFile(ctx, "p", "s", lease, "../file", nil); err == nil {
		t.Fatal("accepted invalid filename")
	}
}
