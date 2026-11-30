package web

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAppInfoIncludesDashboardLegalLinks(t *testing.T) {
	mux := http.NewServeMux()
	RegisterWithConfig(mux, slog.New(slog.NewTextHandler(io.Discard, nil)), Config{
		Version:          "v3.1.4",
		Commit:           "abcdef1234567890",
		PrivacyPolicyURL: "https://dashboard.example.org/privacy#tracking",
		ImprintURL:       "https://dashboard.example.org/imprint",
	})

	req := httptest.NewRequest(http.MethodGet, "/api/app/info", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusOK)
	}

	var got appInfoResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode app info: %v", err)
	}
	if got.Version != "3.1.4" {
		t.Fatalf("version = %q", got.Version)
	}
	if got.Commit != "abcdef1234567890" {
		t.Fatalf("commit = %q", got.Commit)
	}
	if got.CommitShort != "abcdef1" {
		t.Fatalf("commit_short = %q", got.CommitShort)
	}
	if got.PrivacyPolicyURL != "https://dashboard.example.org/privacy" {
		t.Fatalf("privacy_policy_url = %q", got.PrivacyPolicyURL)
	}
	if got.ImprintURL != "https://dashboard.example.org/imprint" {
		t.Fatalf("imprint_url = %q", got.ImprintURL)
	}
}

func TestAppInfoRejectsInvalidLegalLinkSchemes(t *testing.T) {
	mux := http.NewServeMux()
	RegisterWithConfig(mux, slog.New(slog.NewTextHandler(io.Discard, nil)), Config{
		PrivacyPolicyURL: "javascript:alert(1)",
		ImprintURL:       "mailto:legal@example.org",
	})

	req := httptest.NewRequest(http.MethodGet, "/api/app/info", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusOK)
	}
	var got appInfoResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode app info: %v", err)
	}
	if got.PrivacyPolicyURL != "" || got.ImprintURL != "" {
		t.Fatalf("invalid links should be omitted, got %#v", got)
	}
}

func TestAppInfoShutdownDate(t *testing.T) {
	cases := []struct {
		name  string
		value string
		want  string
	}{
		{name: "unset", value: "", want: ""},
		{name: "valid", value: " 2026-12-31 ", want: "2026-12-31"},
		{name: "impossible day", value: "2026-02-30", want: ""},
		{name: "wrong format", value: "31.12.2026", want: ""},
		{name: "html", value: "<script>", want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux := http.NewServeMux()
			RegisterWithConfig(mux, slog.New(slog.NewTextHandler(io.Discard, nil)), Config{ShutdownDate: tc.value})

			rr := httptest.NewRecorder()
			mux.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/app/info", nil))
			if rr.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rr.Code, http.StatusOK)
			}
			var raw map[string]any
			if err := json.Unmarshal(rr.Body.Bytes(), &raw); err != nil {
				t.Fatalf("decode app info: %v", err)
			}
			got, present := raw["shutdown_date"]
			if tc.want == "" {
				if present {
					t.Fatalf("shutdown_date = %v, want field omitted", got)
				}
				return
			}
			if got != tc.want {
				t.Fatalf("shutdown_date = %v, want %q", got, tc.want)
			}
		})
	}
}

func TestIndexVersionsAssets(t *testing.T) {
	mux := http.NewServeMux()
	RegisterWithConfig(mux, slog.New(slog.NewTextHandler(io.Discard, nil)), Config{Version: "2.1.2", Commit: "abcdef1234567890"})
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	body := rr.Body.String()
	for _, want := range []string{`src="/app.js?v=abcdef1"`, `href="/styles.css?v=abcdef1"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("index lacks %s:\n%s", want, body)
		}
	}
}
