package main

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func mkData(n int) []byte {
	b := make([]byte, n)
	rand.New(rand.NewSource(42)).Read(b)
	return b
}
func sum(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

func fileSum(t *testing.T, p string) (string, int64) {
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	h := sha256.New()
	n, _ := io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil)), n
}

func newMgr(t *testing.T) *Manager {
	dir := t.TempDir()
	return NewManager(t.TempDir(), Settings{Dir: dir, Connections: 8, MaxConcurrent: 3, Lang: "ar"})
}

// rangeServer serves data with Range support; slow throttles; cut > 0 drops the
// connection after that many bytes on the first `cutTimes` requests.
func rangeServer(data []byte, slow time.Duration, cut int, cutTimes int32, hits *int32, ranged *int32) *httptest.Server {
	var cuts int32
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(hits, 1)
		start, end := 0, len(data)-1
		if rg := r.Header.Get("Range"); rg != "" {
			atomic.AddInt32(ranged, 1)
			spec := strings.TrimPrefix(rg, "bytes=")
			parts := strings.SplitN(spec, "-", 2)
			start, _ = strconv.Atoi(parts[0])
			if parts[1] != "" {
				end, _ = strconv.Atoi(parts[1])
			}
			w.Header().Set("Content-Range", "bytes "+strconv.Itoa(start)+"-"+strconv.Itoa(end)+"/"+strconv.Itoa(len(data)))
			w.Header().Set("Content-Length", strconv.Itoa(end-start+1))
			w.WriteHeader(206)
		} else {
			w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		}
		body := data[start : end+1]
		if cut > 0 && atomic.AddInt32(&cuts, 1) <= cutTimes {
			w.Write(body[:min(cut, len(body))])
			w.(http.Flusher).Flush()
			panic(http.ErrAbortHandler)
		}
		for off := 0; off < len(body); off += 64 << 10 {
			e := min(off+64<<10, len(body))
			w.Write(body[off:e])
			w.(http.Flusher).Flush()
			if slow > 0 {
				time.Sleep(slow)
			}
		}
	}))
}

func TestSegmentedDownload(t *testing.T) {
	data := mkData(12<<20 + 12345)
	var hits, ranged int32
	srv := rangeServer(data, 0, 0, 0, &hits, &ranged)
	defer srv.Close()
	m := newMgr(t)
	d, err := m.Add(srv.URL+"/big%20file.bin", "", 8)
	if err != nil {
		t.Fatal(err)
	}
	m.Wait(d)
	v := d.View()
	if v.State != "done" {
		t.Fatalf("state %s err %s", v.State, v.Err)
	}
	if v.Conns != 8 || ranged < 8 {
		t.Fatalf("expected 8 segments/range requests, got segs=%d ranged=%d", v.Conns, ranged)
	}
	h, n := fileSum(t, d.Path())
	if n != int64(len(data)) || h != sum(data) {
		t.Fatalf("mismatch size=%d hash=%s", n, h)
	}
	if d.Name != "big file.bin" {
		t.Fatalf("name %q", d.Name)
	}
	if _, err := os.Stat(d.part()); err == nil {
		t.Fatal("part file left behind")
	}
}

func TestPauseResume(t *testing.T) {
	data := mkData(8 << 20)
	var hits, ranged int32
	srv := rangeServer(data, 8*time.Millisecond, 0, 0, &hits, &ranged)
	defer srv.Close()
	m := newMgr(t)
	d, _ := m.Add(srv.URL+"/a.bin", "", 4)
	for d.View().Received < 1<<20 {
		time.Sleep(20 * time.Millisecond)
	}
	m.Pause(d.ID)
	time.Sleep(200 * time.Millisecond)
	v := d.View()
	if v.State != "paused" || v.Received <= 0 || v.Received >= int64(len(data)) {
		t.Fatalf("not paused midway: %+v", v)
	}
	mid := v.Received
	m.Resume(d.ID)
	m.Wait(d)
	if d.View().State != "done" {
		t.Fatalf("after resume: %+v", d.View())
	}
	h, n := fileSum(t, d.Path())
	if n != int64(len(data)) || h != sum(data) {
		t.Fatal("hash mismatch after pause/resume")
	}
	t.Logf("paused at %d of %d bytes, resumed and verified", mid, len(data))
}

func TestResumeAfterRestart(t *testing.T) {
	data := mkData(8 << 20)
	var hits, ranged int32
	srv := rangeServer(data, 8*time.Millisecond, 0, 0, &hits, &ranged)
	defer srv.Close()
	dir, dd := t.TempDir(), t.TempDir()
	m := NewManager(dd, Settings{Dir: dir, Connections: 4, MaxConcurrent: 3, Lang: "en"})
	d, _ := m.Add(srv.URL+"/r.bin", "", 4)
	for d.View().Received < 1<<20 {
		time.Sleep(20 * time.Millisecond)
	}
	m.Pause(d.ID)
	time.Sleep(200 * time.Millisecond)
	m.save()
	// "restart the app": new manager reading the saved state from disk
	m2 := NewManager(dd, Settings{Dir: dir, Connections: 4, MaxConcurrent: 3, Lang: "en"})
	items := m2.List()
	if len(items) != 1 || items[0].View().Received <= 0 {
		t.Fatalf("state not restored: %+v", items)
	}
	got := items[0].View().Received
	m2.Resume(items[0].ID)
	m2.Wait(items[0])
	h, n := fileSum(t, items[0].Path())
	if items[0].View().State != "done" || h != sum(data) || n != int64(len(data)) {
		t.Fatal("restart resume failed")
	}
	t.Logf("restored with %d bytes already on disk, completed OK", got)
}

func TestConnectionDropRetry(t *testing.T) {
	data := mkData(6 << 20)
	var hits, ranged int32
	srv := rangeServer(data, 0, 300<<10, 6, &hits, &ranged) // first 6 requests are cut after 300 KB
	defer srv.Close()
	m := newMgr(t)
	d, _ := m.Add(srv.URL+"/c.bin", "", 4)
	m.Wait(d)
	h, n := fileSum(t, d.Path())
	if d.View().State != "done" || h != sum(data) || n != int64(len(data)) {
		t.Fatalf("retry failed: %+v", d.View())
	}
}

func TestNoRangeServer(t *testing.T) {
	data := mkData(3 << 20)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		w.Write(data)
	}))
	defer srv.Close()
	m := newMgr(t)
	d, _ := m.Add(srv.URL+"/n.bin", "", 8)
	m.Wait(d)
	h, _ := fileSum(t, d.Path())
	v := d.View()
	if v.State != "done" || v.Ranges || v.Conns != 1 || h != sum(data) {
		t.Fatalf("%+v", v)
	}
}

func TestErrorsAndQueue(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	m := newMgr(t)
	d, _ := m.Add(srv.URL+"/x", "", 2)
	m.Wait(d)
	if d.View().State != "error" {
		t.Fatalf("expected error, got %+v", d.View())
	}
	if _, err := m.Add("file:///etc/passwd", "", 1); err == nil {
		t.Fatal("file:// must be rejected")
	}
	// queue: max 1 concurrent
	data := mkData(2 << 20)
	var h1, r1 int32
	s2 := rangeServer(data, 20*time.Millisecond, 0, 0, &h1, &r1)
	defer s2.Close()
	m.SetSettings(Settings{MaxConcurrent: 1})
	a, _ := m.Add(s2.URL+"/1.bin", "", 2)
	b, _ := m.Add(s2.URL+"/2.bin", "", 2)
	time.Sleep(300 * time.Millisecond)
	if a.View().State != "downloading" || b.View().State != "queued" {
		t.Fatalf("queue wrong: %s / %s", a.View().State, b.View().State)
	}
	m.Wait(a)
	m.Wait(b)
	if b.View().State != "done" {
		t.Fatal("second queued item did not finish")
	}
}
