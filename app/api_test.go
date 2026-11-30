package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAPISecurity(t *testing.T) {
	m := newMgr(t)
	srv := httptest.NewServer(NewServer(m))
	defer srv.Close()
	do := func(origin, hdr, host string) int {
		req, _ := http.NewRequest("POST", srv.URL+"/api/add", strings.NewReader(`{"url":"ftp://x"}`))
		if hdr != "" {
			req.Header.Set("X-AdhamGet", hdr)
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		if host != "" {
			req.Host = host
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if c := do("https://evil.example", "1", "127.0.0.1:6412"); c != 403 {
		t.Fatalf("foreign origin got %d", c)
	}
	if c := do("", "", "127.0.0.1:6412"); c != 403 {
		t.Fatalf("missing header got %d", c)
	}
	if c := do("chrome-extension://abc", "1", "evil.example:6412"); c != 403 {
		t.Fatalf("rebinding host got %d", c)
	}
	if c := do("chrome-extension://abc", "1", "127.0.0.1:6412"); c != 400 { // passes guard, bad scheme rejected
		t.Fatalf("extension request got %d", c)
	}
}
