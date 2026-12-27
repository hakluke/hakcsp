package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

func TestDomainsFromCSPStripsSchemesAndPunctuation(t *testing.T) {
	policy := `default-src 'self' https://example.com; script-src https://cdn.example.com:443/app.js https://*.google.com; img-src data: blob:; report-uri https://report.example.com/csp;`
	got := domainsFromCSP(policy)
	want := []string{"example.com", "cdn.example.com", "google.com", "report.example.com"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("domainsFromCSP() = %#v, want %#v", got, want)
	}
}

func TestDomainsFromHeadersReadsAllCSPHeaders(t *testing.T) {
	h := make(http.Header)
	h.Add("Content-Security-Policy", "default-src https://a.example;")
	h.Add("Content-Security-Policy", "script-src https://b.example;")
	h.Add("Content-Security-Policy-Report-Only", "default-src https://c.example https://d.example;")

	got := domainsFromHeaders(h)
	want := []string{"a.example", "b.example", "c.example", "d.example"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("domainsFromHeaders() = %#v, want %#v", got, want)
	}
}

func TestDomainsFromHTMLMetaTag(t *testing.T) {
	page := `<html><head>
<meta content="default-src 'self' https://meta.example.com; script-src https://cdn.meta.example;" http-equiv="Content-Security-Policy">
<meta http-equiv='content-security-policy' content='img-src https://img.example.org'>
</head></html>`
	got := domainsFromHTML(page)
	want := []string{"meta.example.com", "cdn.meta.example", "img.example.org"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("domainsFromHTML() = %#v, want %#v", got, want)
	}
}

func TestNewHTTPClientSetsTimeout(t *testing.T) {
	client := newHTTPClient(10)
	if client.Timeout != 10*time.Second {
		t.Fatalf("Timeout = %v, want 10s", client.Timeout)
	}
	fallback := newHTTPClient(0)
	if fallback.Timeout != 10*time.Second {
		t.Fatalf("fallback Timeout = %v, want 10s", fallback.Timeout)
	}
}

func TestFetchDomainsReadsHeadersAndMeta(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Content-Security-Policy", "default-src https://header.example;")
		w.Header().Add("Content-Security-Policy", "script-src https://second.example;")
		w.Header().Set("Content-Security-Policy-Report-Only", "default-src https://report-only.example;")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, `<html><head><meta http-equiv="Content-Security-Policy" content="default-src https://meta.example;"></head><body>ok</body></html>`)
	}))
	defer srv.Close()

	got, err := fetchDomains(newHTTPClient(5), srv.URL)
	if err != nil {
		t.Fatalf("fetchDomains() error: %v", err)
	}
	want := []string{"header.example", "second.example", "report-only.example", "meta.example"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("fetchDomains() = %#v, want %#v", got, want)
	}
}

func TestFetchDomainsAcceptsUntrustedTLS(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src https://tls.example;")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	got, err := fetchDomains(newHTTPClient(5), srv.URL)
	if err != nil {
		t.Fatalf("fetchDomains() error: %v", err)
	}
	want := []string{"tls.example"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("fetchDomains() = %#v, want %#v", got, want)
	}
}

func TestFetchDomainsTimesOut(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(500 * time.Millisecond):
			w.WriteHeader(http.StatusOK)
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()

	client := &http.Client{Timeout: 50 * time.Millisecond}
	_, err := fetchDomains(client, srv.URL)
	if err == nil {
		t.Fatal("expected timeout error")
	}
}
