package adscrawl

import (
	"fmt"
	"regexp"
	"strings"
)

// APIError describes a non-2xx API response. Body is redacted before exposure.
// ID may be a browser profile that needs cleanup after a failed launch.
type APIError struct {
	Status    int
	Code      string
	ID        string
	TraceID   string
	RequestID string
	Body      any
	message   string
}

func (e *APIError) Error() string { return e.message }

type TimeoutError struct{ TimeoutMS int64 }

func (e *TimeoutError) Error() string {
	return fmt.Sprintf("AdsCrawl request timed out after %dms. Remote work may still be running; inspect sessions before retrying.", e.TimeoutMS)
}

type ConnectionError struct{}

func (e *ConnectionError) Error() string {
	return "Unable to complete the AdsCrawl request. Check your network and service availability."
}

type ResponseError struct{ Message string }

func (e *ResponseError) Error() string { return e.Message }

var (
	secretQuery = regexp.MustCompile(`(?i)([?&](?:token|controlToken|cdpToken|leaseId|apiKey|api_key)=)[^&#\s"<>]+`)
	proxyAuth   = regexp.MustCompile(`(?i)(\b(?:https?|socks5)://)[^\s/@]+:[^\s/@]+@`)
)

func redactString(s string, secrets []string) string {
	for _, secret := range secrets {
		if secret != "" {
			s = strings.ReplaceAll(s, secret, "[REDACTED]")
		}
	}
	s = secretQuery.ReplaceAllString(s, "${1}[REDACTED]")
	return proxyAuth.ReplaceAllString(s, "${1}[REDACTED]@")
}

func sensitiveKey(key string) bool {
	switch strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(key, "-", ""), "_", "")) {
	case "apikey", "xapikey", "authorization", "password", "username", "cookie", "cookies", "token", "controltoken", "cdptoken", "leaseid", "connectionid", "websocketdebuggerurl", "cdpbaseurl", "controlurl", "connecturl":
		return true
	}
	return false
}

func redactValue(v any, secrets []string) any {
	switch value := v.(type) {
	case string:
		return redactString(value, secrets)
	case []any:
		out := make([]any, len(value))
		for i, item := range value {
			out[i] = redactValue(item, secrets)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(value))
		for key, item := range value {
			if sensitiveKey(key) {
				out[key] = "[REDACTED]"
			} else {
				out[key] = redactValue(item, secrets)
			}
		}
		return out
	default:
		return v
	}
}

func collectSecrets(v any, out *[]string) {
	switch value := v.(type) {
	case map[string]any:
		for key, item := range value {
			if key == "cookies" {
				if cookies, ok := item.([]any); ok {
					for _, cookie := range cookies {
						if c, ok := cookie.(map[string]any); ok {
							if text, ok := c["value"].(string); ok && text != "" {
								*out = append(*out, text)
							}
						}
					}
				}
			}
			lower := strings.ToLower(key)
			if lower == "password" || lower == "username" || lower == "token" || lower == "controltoken" || lower == "cdptoken" || lower == "leaseid" {
				if text, ok := item.(string); ok && text != "" {
					*out = append(*out, text)
				}
			}
			collectSecrets(item, out)
		}
	case []any:
		for _, item := range value {
			collectSecrets(item, out)
		}
	}
}
