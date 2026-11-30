package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// A link that dies mid-download is edited to a fresh link and continues, not restarts.
func TestEditDeadLink(t *testing.T) {
	data := mkData(10 << 20)
	var served2 int64
	var dead int32
	mux := http.NewServeMux()
	serve := func(count *int64, killable bool) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if killable && atomic.LoadInt32(&dead) == 1 {
				http.Error(w, "link expired", 403)
				return
			}
			start, end := 0, len(data)-1
			if rg := r.Header.Get("Range"); rg != "" {
				p := strings.SplitN(strings.TrimPrefix(rg, "bytes="), "-", 2)
				start, _ = strconv.Atoi(p[0])
				if p[1] != "" {
					end, _ = strconv.Atoi(p[1])
				}
				w.Header().Set("Content-Range", "bytes "+strconv.Itoa(start)+"-"+strconv.Itoa(end)+"/"+strconv.Itoa(len(data)))
				w.Header().Set("Content-Length", strconv.Itoa(end-start+1))
				w.WriteHeader(206)
			}
			body := data[start : end+1]
			for off := 0; off < len(body); off += 64 << 10 {
				e := min(off+64<<10, len(body))
				if killable && atomic.LoadInt32(&dead) == 1 {
					panic(http.ErrAbortHandler)
				}
				w.Write(body[off:e])
				w.(http.Flusher).Flush()
				if count != nil && r.Header.Get("Range") != "bytes=0-0" {
					atomic.AddInt64(count, int64(e-off))
				}
				time.Sleep(10 * time.Millisecond)
			}
		}
	}
	mux.HandleFunc("/old/f.bin", serve(nil, true))
	mux.HandleFunc("/new/f.bin", serve(&served2, false))
	mux.HandleFunc("/other/f.bin", func(w http.ResponseWriter, r *http.Request) { // a different (smaller) file
		w.Header().Set("Content-Length", "1000")
		w.Write(make([]byte, 1000))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	m := newMgr(t)
	d, _ := m.Add(srv.URL+"/old/f.bin", "", 4)
	for d.View().Received < 2<<20 {
		time.Sleep(5 * time.Millisecond)
	}
	atomic.StoreInt32(&dead, 1) // the link "expires"
	m.Wait(d)
	v := d.View()
	if v.State != "error" {
		t.Fatalf("expected error after link died, got %+v", v)
	}
	have := v.Received
	if have <= 0 || have >= int64(len(data)) {
		t.Fatalf("bad partial %d", have)
	}
	if err := m.UpdateURL(d.ID, srv.URL+"/new/f.bin", ""); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	m.Wait(d)
	h, n := fileSum(t, d.Path())
	if d.View().State != "done" || n != int64(len(data)) || h != sum(data) {
		t.Fatalf("after edit: %+v", d.View())
	}
	if got := atomic.LoadInt64(&served2); got > int64(len(data))-have+(1<<20) {
		t.Fatalf("restarted instead of continuing: new link served %d bytes, partial was %d", got, have)
	}
	t.Logf("had %d bytes, new link served only %d of %d bytes", have, atomic.LoadInt64(&served2), len(data))

	// editing to a link whose file differs restarts cleanly (size check)
	d2, _ := m.Add(srv.URL+"/old/f.bin", "", 2)
	m.Wait(d2)
	if d2.View().State != "error" {
		t.Fatal("expected error on dead link")
	}
	m.UpdateURL(d2.ID, srv.URL+"/other/f.bin", "")
	time.Sleep(100 * time.Millisecond)
	m.Wait(d2)
	if d2.View().State != "done" || d2.View().Size != 1000 {
		t.Fatalf("different-file edit: %+v", d2.View())
	}
	if err := m.UpdateURL(d2.ID, "javascript:x", ""); err == nil {
		t.Fatal("bad scheme accepted")
	}
}
