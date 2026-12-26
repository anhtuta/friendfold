package httpx

import (
	"bytes"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
)

func uploadRequest(t *testing.T, data []byte, fields ...string) *http.Request {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for _, field := range fields {
		fw, err := mw.CreateFormFile(field, "photo.jpg")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fw.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, "/", &body)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	return r
}

func TestReadUpload(t *testing.T) {
	t.Parallel()
	const limit = 1 << 10
	atLimit := bytes.Repeat([]byte("a"), limit)
	notMultipart := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(atLimit))
	cases := []struct {
		name    string
		req     *http.Request
		msg     string // UploadError message
		tooBig  bool
		content []byte
	}{
		{"file at the limit", uploadRequest(t, atLimit, "file"), "", false, atLimit},
		{"one byte over", uploadRequest(t, append([]byte("b"), atLimit...), "file"), "", true, nil},
		{"body over the slack", uploadRequest(t, make([]byte, limit+multipartSlack+1), "file"), "", true, nil},
		{"not multipart", notMultipart, "multipart body is invalid", false, nil},
		{"no file", uploadRequest(t, nil), "file is required", false, nil},
		{"two files", uploadRequest(t, atLimit, "file", "file"), "file is required", false, nil},
		{"wrong field", uploadRequest(t, atLimit, "photo"), "unexpected file field", false, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := ReadUpload(httptest.NewRecorder(), tc.req, limit)
			var ue UploadError
			switch {
			case tc.tooBig:
				if !errors.Is(err, ErrUploadTooLarge) {
					t.Fatalf("err = %v, want ErrUploadTooLarge", err)
				}
			case tc.msg != "":
				if !errors.As(err, &ue) || ue.Msg != tc.msg {
					t.Fatalf("err = %v, want %q", err, tc.msg)
				}
			default:
				if err != nil || !bytes.Equal(got, tc.content) {
					t.Fatalf("got %d bytes, %v", len(got), err)
				}
			}
		})
	}
}
