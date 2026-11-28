package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type release struct {
	Version     string `json:"version"`
	Build       int    `json:"build"`
	Changelog   string `json:"changelog"`
	URL         string `json:"url"`
	Date        int64  `json:"date"`
	DownloadURL string `json:"download_url,omitempty"`
}

type releaseList struct {
	Stable *release `json:"release"`
	Dev    *release `json:"dev"`
}

type githubRelease struct {
	Tag         string    `json:"tag_name"`
	Draft       bool      `json:"draft"`
	Prerelease  bool      `json:"prerelease"`
	PublishedAt time.Time `json:"published_at"`
	Body        string    `json:"body"`
	URL         string    `json:"html_url"`
	Assets      []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

// Older releases used two components (v0.6). A prerelease suffix is part of
// the display version, but Android computes versionCode from the numbers only.
var versionTag = regexp.MustCompile(`^v?([0-9]+)\.([0-9]+)(?:\.([0-9]+))?(?:[-+][0-9A-Za-z.+-]+)?$`)

func (g githubRelease) metadata() *release {
	parts := versionTag.FindStringSubmatch(g.Tag)
	if g.Draft || g.PublishedAt.IsZero() || parts == nil || g.URL == "" {
		return nil
	}
	build := 0
	for _, part := range parts[1:] {
		build *= 100
		if part != "" {
			n, err := strconv.Atoi(part)
			if err != nil {
				return nil
			}
			build += n
		}
	}
	r := &release{Version: strings.TrimPrefix(g.Tag, "v"), Build: build,
		Changelog: g.Body, URL: g.URL, Date: g.PublishedAt.Unix()}
	for _, asset := range g.Assets {
		if strings.EqualFold(path.Ext(asset.Name), ".apk") {
			r.DownloadURL = asset.URL
			break
		}
	}
	return r
}

type releaseCache struct {
	client *http.Client
	source string

	mu        sync.Mutex
	nextFetch time.Time
	data      *releaseList
}

func (c *releaseCache) fetch(ctx context.Context) (*releaseList, error) {
	var releases releaseList
	for page := 1; ; page++ {
		url := fmt.Sprintf("%s?per_page=100&page=%d", c.source, page)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("User-Agent", "rfm-radio-web")
		resp, err := c.client.Do(req)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return nil, fmt.Errorf("GitHub releases: %s", resp.Status)
		}
		var rows []githubRelease
		err = json.NewDecoder(resp.Body).Decode(&rows)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			r := row.metadata()
			slot := &releases.Stable
			if row.Prerelease {
				slot = &releases.Dev
			}
			if r != nil && (*slot == nil || r.Date > (*slot).Date) {
				*slot = r
			}
		}
		if !strings.Contains(resp.Header.Get("Link"), `rel="next"`) {
			break
		}
	}
	if releases.Stable == nil {
		return nil, fmt.Errorf("no published stable Android release")
	}
	return &releases, nil
}

func (c *releaseCache) get() *releaseList {
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Now().Before(c.nextFetch) {
		return c.data
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	data, err := c.fetch(ctx)
	if err != nil {
		log.Printf("refreshing releases: %v", err)
		c.nextFetch = time.Now().Add(time.Minute)
		return c.data
	}
	c.data = data
	c.nextFetch = time.Now().Add(time.Hour)
	return data
}

func (c *releaseCache) serve(w http.ResponseWriter, req *http.Request) {
	data := c.get()
	w.Header().Set("Cache-Control", "no-store")
	if data == nil {
		w.Header().Set("Retry-After", "60")
		http.Error(w, "Release information temporarily unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if req.URL.Path == "/app_version.json" {
		json.NewEncoder(w).Encode(map[string]*release{"latest": data.Stable})
		return
	}
	json.NewEncoder(w).Encode(data)
}
