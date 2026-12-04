package adscrawl

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

func cloudFilePath(browserID, sessionID string) (string, error) {
	id, err := validateID(browserID)
	if err != nil {
		return "", err
	}
	session, err := validateID(sessionID)
	if err != nil {
		return "", err
	}
	return "/cloud-browsers/" + id + "/sessions/" + session, nil
}

var leaseIDPattern = regexp.MustCompile(`^[a-f0-9]{32}$`)

func fileLeaseHeaders(lease CloudFileLease) (http.Header, error) {
	if lease.CDPToken == "" || strings.ContainsAny(lease.CDPToken, "\r\n") || !leaseIDPattern.MatchString(lease.ConnectionID) || !leaseIDPattern.MatchString(lease.LeaseID) {
		return nil, errors.New("invalid CDP file lease")
	}
	h := http.Header{}
	h.Set("X-Cloud-CDP-Token", lease.CDPToken)
	h.Set("X-Cloud-CDP-Connection", lease.ConnectionID)
	h.Set("X-Cloud-CDP-Lease", lease.LeaseID)
	return h, nil
}

func (s *CloudBrowsersService) CDPEndpoint(ctx context.Context, browserID, sessionID string) (CloudCDPEndpoint, error) {
	path, err := cloudFilePath(browserID, sessionID)
	if err != nil {
		return CloudCDPEndpoint{}, err
	}
	return requestJSON[CloudCDPEndpoint](s.client, ctx, http.MethodGet, path+"/cdp-endpoint", nil, 0, true, func(v map[string]any) bool { return okValue(v) && stringValue(v, "webSocketDebuggerUrl") })
}

func (s *CloudBrowsersService) UploadFile(ctx context.Context, browserID, sessionID string, lease CloudFileLease, name string, data []byte) (CloudUploadedFile, error) {
	path, err := cloudFilePath(browserID, sessionID)
	if err != nil {
		return CloudUploadedFile{}, err
	}
	headers, err := fileLeaseHeaders(lease)
	if err != nil {
		return CloudUploadedFile{}, err
	}
	invalid := len(name) == 0 || len(name) > 240 || !utf8.ValidString(name) || strings.TrimSpace(name) != name || name == "." || name == ".." || strings.ContainsAny(name, "/\\")
	for _, ch := range name {
		if ch < 32 || ch == 127 {
			invalid = true
		}
	}
	if invalid {
		return CloudUploadedFile{}, errors.New("invalid upload filename")
	}
	if len(data) > 32<<20 {
		return CloudUploadedFile{}, errors.New("upload exceeds 32 MiB")
	}
	headers.Set("X-Cloud-File-Name", strings.ReplaceAll(url.QueryEscape(name), "+", "%20"))
	headers.Set("Content-Type", "application/octet-stream")
	headers.Set("Content-Length", strconv.Itoa(len(data)))
	return requestJSON[CloudUploadedFile](s.client, ctx, http.MethodPost, path+"/files", &binaryRequest{data: data, headers: headers}, 0, true, func(v map[string]any) bool { return stringValue(v, "fileId") && numberValue(v, "size") })
}

func (s *CloudBrowsersService) ListDownloads(ctx context.Context, browserID, sessionID string, lease CloudFileLease) (CloudDownloads, error) {
	path, err := cloudFilePath(browserID, sessionID)
	if err != nil {
		return CloudDownloads{}, err
	}
	headers, err := fileLeaseHeaders(lease)
	if err != nil {
		return CloudDownloads{}, err
	}
	return requestJSON[CloudDownloads](s.client, ctx, http.MethodGet, path+"/downloads", &binaryRequest{headers: headers}, 0, true, func(v map[string]any) bool { return arrayValue(v, "downloads") })
}

func (s *CloudBrowsersService) DownloadFile(ctx context.Context, browserID, sessionID, fileID string, lease CloudFileLease) ([]byte, error) {
	path, err := cloudFilePath(browserID, sessionID)
	if err != nil {
		return nil, err
	}
	file, err := validateID(fileID)
	if err != nil {
		return nil, err
	}
	headers, err := fileLeaseHeaders(lease)
	if err != nil {
		return nil, err
	}
	return s.client.request(ctx, http.MethodGet, path+"/downloads/"+file+"/content", &binaryRequest{headers: headers, limit: 128 << 20}, 0, true)
}
