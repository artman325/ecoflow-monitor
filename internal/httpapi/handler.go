package httpapi

import (
	"net/http"
	"sync/atomic"
)

// NewHandler returns the HTTP API handler.
// GET /raw serves the latest response stored in resp.
// resp must hold a value before the handler serves requests.
func NewHandler(resp *atomic.Pointer[[]byte]) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /raw", func(w http.ResponseWriter, req *http.Request) {
		data := resp.Load()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(*data)
	})
	return mux
}
