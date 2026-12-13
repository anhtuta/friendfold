package post

import (
	"errors"
	"io"
	"net/http"
)

// multipartSlack allows for multipart headers around the file.
const multipartSlack = 64 << 10

// readUploadFile reads the single multipart field "file", at most maxBytes.
// It mirrors the profile handler's reader (see TD-09 in docs/tech-debt.md).
func readUploadFile(w http.ResponseWriter, r *http.Request, maxBytes int) ([]byte, error) {
	r.Body = http.MaxBytesReader(w, r.Body, int64(maxBytes)+multipartSlack)
	if err := r.ParseMultipartForm(int64(maxBytes) + multipartSlack); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return nil, ErrTooLarge
		}
		return nil, ValidationError{Msg: "multipart body is invalid"}
	}
	form := r.MultipartForm
	if form == nil {
		return nil, ValidationError{Msg: "file is required"}
	}
	defer func() { _ = form.RemoveAll() }()
	for name := range form.File {
		if name != "file" {
			return nil, ValidationError{Msg: "unexpected file field"}
		}
	}
	files := form.File["file"]
	if len(files) != 1 {
		return nil, ValidationError{Msg: "file is required"}
	}
	f, err := files[0].Open()
	if err != nil {
		return nil, ValidationError{Msg: "file is required"}
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, int64(maxBytes)+1))
	if err != nil {
		return nil, ValidationError{Msg: "file is required"}
	}
	if len(raw) > maxBytes {
		return nil, ErrTooLarge
	}
	return raw, nil
}
