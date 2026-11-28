package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestUpdateContracts(t *testing.T) {
	requests := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		switch requests {
		case 1:
			w.Header().Set("Link", `<https://example.test/releases?page=2>; rel="next"`)
			w.Write([]byte(`[
				{"tag_name":"v0.12.0","draft":true,"published_at":"2026-03-01T00:00:00Z","html_url":"draft"},
				{"tag_name":"v0.11.0-dev1","prerelease":true,"published_at":"2026-02-01T00:00:00Z","html_url":"preview"},
				{"tag_name":"v0.6","published_at":"2020-01-01T00:00:00Z","html_url":"old"}
			]`))
		case 2:
			if r.URL.Query().Get("page") != "2" {
				t.Error("expected second page")
			}
			w.Write([]byte(`[{"tag_name":"v0.10.0","published_at":"2026-01-01T00:00:00Z","body":"notes","html_url":"stable",
				"assets":[{"name":"fmbin","browser_download_url":"binary"},{"name":"radio.apk","browser_download_url":"apk"}]}]`))
		default:
			http.Error(w, "rate limited", http.StatusForbidden)
		}
	}))
	defer upstream.Close()
	cache := &releaseCache{client: upstream.Client(), source: upstream.URL}
	h := handler(cache)
	get := func(route string, want int) map[string]release {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", route, nil))
		if w.Code != want {
			t.Fatalf("%s: %d, %s", route, w.Code, w.Body)
		}
		var result map[string]release
		if want == 200 {
			if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
		}
		return result
	}
	latest := get("/app_version.json", 200)["latest"]
	if latest.Version != "0.10.0" || latest.Build != 1000 || latest.URL != "stable" || latest.Changelog != "notes" || latest.DownloadURL != "apk" {
		t.Fatalf("unexpected stable release: %+v", latest)
	}
	list := get("/api/releases", 200)
	if list["release"] != latest || list["dev"].Build != 1100 || list["dev"].Version != "0.11.0-dev1" || requests != 2 {
		t.Fatalf("unexpected cached list: %+v (%d requests)", list, requests)
	}
	cache.nextFetch = time.Time{}
	if get("/app_version.json", 200)["latest"] != latest || requests != 3 {
		t.Fatal("expected stale release during upstream failure")
	}
	cache.data = nil
	get("/app_version.json", 503)
}

func TestSite(t *testing.T) {
	h := handler(&releaseCache{})
	for _, tc := range []struct {
		url, mime string
		code      int
	}{
		{"/?ref=app&hl=ru", "text/html", 200},
		{"/images/tuner-live.webp", "image/webp", 200},
		{"/images/", "text/plain", 404},
		{"/missing", "text/plain", 404},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", tc.url, nil))
		if w.Code != tc.code || !strings.HasPrefix(w.Header().Get("Content-Type"), tc.mime) {
			t.Errorf("%s: %d %s", tc.url, w.Code, w.Header().Get("Content-Type"))
		}
	}
}
