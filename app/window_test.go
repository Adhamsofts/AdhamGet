package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// captures the URLs the app would open in its own windows
func captureWindows(t *testing.T) (get func() []string) {
	var mu sync.Mutex
	var urls []string
	old := openWindow
	openWindow = func(u string, w, h int) { mu.Lock(); urls = append(urls, u); mu.Unlock() }
	t.Cleanup(func() { openWindow = old })
	return func() []string { mu.Lock(); defer mu.Unlock(); return append([]string(nil), urls...) }
}

func TestDownloadWindowAndItemAPI(t *testing.T) {
	get := captureWindows(t)
	data := mkData(3<<20 + 77)
	var hits, ranged int32
	files := rangeServer(data, 5*time.Millisecond, 0, 0, &hits, &ranged)
	defer files.Close()
	m := newMgr(t)
	api := httptest.NewServer(NewServer(m))
	defer api.Close()

	post := func(path, body string) {
		req, _ := http.NewRequest("POST", api.URL+path, strings.NewReader(body))
		req.Header.Set("X-AdhamGet", "1")
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil || resp.StatusCode != 200 {
			t.Fatalf("%s: %v %v", path, err, resp)
		}
		resp.Body.Close()
	}
	post("/api/add", `{"url":"`+files.URL+`/a.bin","conns":4}`)
	time.Sleep(300 * time.Millisecond)
	w := get()
	if len(w) != 1 || !strings.Contains(w[0], "/dl.html?id=") {
		t.Fatalf("expected one download window, got %v", w)
	}
	id := strings.SplitN(w[0], "id=", 2)[1]

	// item API: size, received, speed and per-connection parts
	var out struct{ Item View }
	for i := 0; i < 100; i++ {
		resp, err := http.Get(api.URL + "/api/item?id=" + id)
		if err != nil {
			t.Fatal(err)
		}
		json.NewDecoder(resp.Body).Decode(&out)
		resp.Body.Close()
		if out.Item.State == "done" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	v := out.Item
	if v.State != "done" || v.Size != int64(len(data)) || v.Received != v.Size || len(v.Segs) != 4 {
		t.Fatalf("bad item view: %+v", v)
	}
	if resp, _ := http.Get(api.URL + "/api/item?id=nope"); resp.StatusCode != 404 {
		t.Fatalf("unknown id should be 404, got %d", resp.StatusCode)
	}

	// the window is polling, so asking for it again does not open a second one
	post("/api/action", `{"id":"`+id+`","action":"window"}`)
	time.Sleep(100 * time.Millisecond)
	if n := len(get()); n != 1 {
		t.Fatalf("window opened twice: %v", get())
	}

	// the setting turns the popup off
	post("/api/settings", `{"popup":"off"}`)
	post("/api/add", `{"url":"`+files.URL+`/b.bin"}`)
	time.Sleep(200 * time.Millisecond)
	if n := len(get()); n != 1 {
		t.Fatalf("popup=off still opened a window: %v", get())
	}
}

func TestWebFilesEmbedded(t *testing.T) {
	for _, f := range []string{"dl.html", "dl.js", "app.css"} {
		if b, err := webFS.ReadFile(f); err != nil || len(b) < 50 {
			t.Fatalf("%s not embedded: %v", f, err)
		}
	}
}
