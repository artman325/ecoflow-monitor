package httpapi

import (
	"fmt"
	"io"
	"net/http"
	"sync/atomic"
	"time"
)

// NewHandler returns the HTTP API handler.
// GET /raw serves the latest response stored in resp.
// resp must hold a value before the handler serves requests.
func NewHandler(resp *atomic.Pointer[[]byte], errWriter io.Writer) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /raw", func(w http.ResponseWriter, req *http.Request) {
		data := resp.Load()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(*data)
	})
	mux.HandleFunc("GET /widget", func(w http.ResponseWriter, req *http.Request) {
		data := resp.Load()

		html, err := buildHTMLWidget(time.Now(), *data)
		if err != nil {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`internal server error`))
			fmt.Fprintf(errWriter, "http: widget: %v\n", err)
		} else {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(html)
		}
	})
	return mux
}
