package httpx

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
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

// slowBody sends its first half, pauses, then sends the rest.
type slowBody struct {
	first, rest io.Reader
	pause       time.Duration
	paused      bool
}

func (b *slowBody) Read(p []byte) (int, error) {
	if n, err := b.first.Read(p); err == nil {
		return n, nil
	}
	if !b.paused {
		b.paused = true
		time.Sleep(b.pause)
	}
	return b.rest.Read(p)
}

// Runs behind the real middleware, whose response wrappers must let the
// deadline changes through.
func TestReadUploadOutlivesServerTimeouts(t *testing.T) {
	t.Parallel()
	const limit = 1 << 10
	readErrs := make(chan error, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/upload", func(w http.ResponseWriter, r *http.Request) {
		_, err := ReadUpload(w, r, limit)
		readErrs <- err
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/other", func(_ http.ResponseWriter, r *http.Request) {
		_, err := io.ReadAll(r.Body)
		readErrs <- err
	})
	srv := httptest.NewUnstartedServer(AccessLog(slog.New(slog.NewTextHandler(io.Discard, nil)))(Recover(mux)))
	srv.Config.ReadTimeout = 200 * time.Millisecond
	srv.Config.WriteTimeout = 300 * time.Millisecond
	srv.Start()
	t.Cleanup(srv.Close)

	send := func(path string) (*http.Response, error) {
		form := uploadRequest(t, make([]byte, limit), "file")
		raw, err := io.ReadAll(form.Body)
		if err != nil {
			t.Fatal(err)
		}
		half := len(raw) / 2
		req, err := http.NewRequest(http.MethodPost, srv.URL+path, &slowBody{
			first: bytes.NewReader(raw[:half]), rest: bytes.NewReader(raw[half:]), pause: 600 * time.Millisecond,
		})
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", form.Header.Get("Content-Type"))
		return srv.Client().Do(req)
	}

	res, err := send("/upload")
	if err != nil {
		t.Fatalf("slow upload: %v", err)
	}
	_ = res.Body.Close()
	if err := <-readErrs; err != nil || res.StatusCode != http.StatusNoContent {
		t.Fatalf("slow upload = %d, read err %v", res.StatusCode, err)
	}

	if res, err := send("/other"); err == nil {
		_ = res.Body.Close()
	}
	if err := <-readErrs; err == nil {
		t.Fatal("a slow body on another route was not cut off")
	}
}
