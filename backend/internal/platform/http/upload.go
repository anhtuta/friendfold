package httpx

import (
	"errors"
	"io"
	"net/http"
	"time"
)

// Upload requests replace the server's shorter timeouts. Two minutes lets a
// 0.7 Mbit/s connection send 10 MiB; the rest is for waiting for an image slot,
// processing, storage and the response.
const (
	uploadReadTimeout  = 2 * time.Minute
	uploadWriteTimeout = 3 * time.Minute
)

// multipartSlack allows for multipart headers around the file.
const multipartSlack = 64 << 10

// ErrUploadTooLarge is a file over the caller's limit.
var ErrUploadTooLarge = errors.New("upload too large")

// UploadError is a malformed upload. Its message is safe to show to the client.
type UploadError struct{ Msg string }

func (e UploadError) Error() string { return e.Msg }

// ReadUpload reads the single multipart field "file", at most maxBytes. It
// returns ErrUploadTooLarge or an UploadError, and leaves no temp files behind.
func ReadUpload(w http.ResponseWriter, r *http.Request, maxBytes int) ([]byte, error) {
	// Best effort: a writer without deadlines (tests) keeps the server's limits.
	rc, now := http.NewResponseController(w), time.Now()
	_ = rc.SetReadDeadline(now.Add(uploadReadTimeout))
	_ = rc.SetWriteDeadline(now.Add(uploadWriteTimeout))

	r.Body = http.MaxBytesReader(w, r.Body, int64(maxBytes)+multipartSlack)
	if err := r.ParseMultipartForm(int64(maxBytes) + multipartSlack); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return nil, ErrUploadTooLarge
		}
		return nil, UploadError{Msg: "multipart body is invalid"}
	}
	form := r.MultipartForm
	defer func() { _ = form.RemoveAll() }()
	for name := range form.File {
		if name != "file" {
			return nil, UploadError{Msg: "unexpected file field"}
		}
	}
	files := form.File["file"]
	if len(files) != 1 {
		return nil, UploadError{Msg: "file is required"}
	}
	f, err := files[0].Open()
	if err != nil {
		return nil, UploadError{Msg: "file is required"}
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, int64(maxBytes)+1))
	if err != nil {
		return nil, UploadError{Msg: "file is required"}
	}
	if len(raw) > maxBytes {
		return nil, ErrUploadTooLarge
	}
	return raw, nil
}
