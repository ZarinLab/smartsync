package rest

import (
	"bytes"
	"context"
	"net/http/httptest"
	"testing"

	"openappsec.io/httputils/responses"
)

func TestResponseHeaders(t *testing.T) {
	ctx := context.Background()
	assertResponse := func(w *httptest.ResponseRecorder, expected string, data []byte) {
		t.Helper()
		if w.Code != 200 || w.Header().Get("Content-Type") != expected ||
			w.Header().Get("X-Content-Type-Options") != "nosniff" ||
			w.Header().Get("Content-Security-Policy") != "default-src 'none'; sandbox" ||
			!bytes.Equal(data, w.Body.Bytes()) {
			t.Fatalf("unexpected response %d %v", w.Code, w.Header())
		}
	}
	w := httptest.NewRecorder()
	data := []byte(`{"value":"<tag>"}`)
	responses.HTTPReturn(ctx, w, 200, data, false)
	assertResponse(w, "application/json; charset=UTF-8", data)
}
