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
		switch r.URL.Path {
		case "/plain":
			w.Write(plain)
		case "/compressed":
			w.Write(compressed.Bytes())
		case "/truncated":
			w.Write(compressed.Bytes()[:compressed.Len()-3])
		default:
			http.NotFound(w, r)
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
