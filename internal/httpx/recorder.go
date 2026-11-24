package httpx

import (
	"bytes"
	"net/http"
)

type Recorder struct {
	header http.Header
	body   bytes.Buffer
	status int
}

func NewRecorder() *Recorder {
	return &Recorder{header: make(http.Header), status: http.StatusOK}
}

func (r *Recorder) Header() http.Header {
	return r.header
}

func (r *Recorder) WriteHeader(status int) {
	r.status = status
}

func (r *Recorder) Write(payload []byte) (int, error) {
	return r.body.Write(payload)
}

func (r *Recorder) Status() int {
	return r.status
}

func (r *Recorder) Flush(w http.ResponseWriter) {
	for key, values := range r.header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}
	w.WriteHeader(r.status)
	_, _ = w.Write(r.body.Bytes())
}
