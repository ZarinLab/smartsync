package s3repository

import (
	"bytes"
	"compress/gzip"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetFileRaw(t *testing.T) {
	plain := []byte(`{"synthetic":true}`)
	var compressed bytes.Buffer
	w := gzip.NewWriter(&compressed)
	if _, err := w.Write(plain); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(tenantIDHeader) != "sample" {
			t.Error("tenant header missing")
		}
		var payload []byte
		switch r.URL.Path {
		case "/plain":
			payload = plain
		case "/compressed":
			payload = compressed.Bytes()
		case "/truncated":
			payload = compressed.Bytes()[:compressed.Len()-3]
		default:
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if _, err := bytes.NewReader(payload).WriteTo(w); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	a := Adapter{baseURL: server.URL, HTTPClient: server.Client()}
	for _, key := range []string{"plain", "compressed", "truncated", "missing", ""} {
		got, zipped, err := a.GetFileRaw(context.Background(), "sample", key)
		if key == "plain" || key == "compressed" {
			if err != nil || !bytes.Equal(got, plain) || zipped != (key == "compressed") {
				t.Errorf("%q: %q, compressed=%v, %v", key, got, zipped, err)
			}
		} else if err == nil {
			t.Errorf("accepted %q", key)
		}
	}
}
