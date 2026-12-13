package profile

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	httpx "github.com/anhtuta/friendfold/backend/internal/platform/http"
	"github.com/anhtuta/friendfold/backend/internal/platform/imaging"
	"github.com/anhtuta/friendfold/backend/internal/platform/session"
)

// busyService returns a media service whose image slots are all taken.
// The slot limit itself is tested in internal/platform/imaging.
func busyService(t *testing.T) (*Service, *memBlob) {
	t.Helper()
	svc, store := testMediaService(t)
	svc.images = imaging.NewProcessor(2, 10*time.Millisecond)
	for i := 0; i < 2; i++ {
		release, err := svc.images.Acquire(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(release)
	}
	return svc, store
}

func TestUploadBusyWhenNoSlotFrees(t *testing.T) {
	t.Parallel()
	svc, store := busyService(t)
	_, err := svc.UploadImage(context.Background(), 1, "203.0.113.9", KindAvatar, encodeJPEG(t, 8, 8))
	if !errors.Is(err, ErrMediaBusy) {
		t.Fatalf("err = %v, want ErrMediaBusy", err)
	}
	if len(store.data) != 0 {
		t.Fatal("busy upload stored an object")
	}
}

func TestUploadInvalidImageMapsToProfileError(t *testing.T) {
	t.Parallel()
	svc, _ := testMediaService(t)
	_, err := svc.UploadImage(context.Background(), 1, "203.0.113.9", KindAvatar, []byte("not an image at all"))
	if !errors.Is(err, ErrInvalidImage) {
		t.Fatalf("err = %v, want ErrInvalidImage", err)
	}
}

func TestHandlerUploadBusy(t *testing.T) {
	t.Parallel()
	svc, _ := busyService(t)
	sess := session.NewStore(svc.cache.rdb)
	sid, err := sess.Create(context.Background(), session.Record{UserID: 1})
	if err != nil {
		t.Fatal(err)
	}
	r := chi.NewRouter()
	NewHandler(svc, sess, "http://localhost:3000").Mount(r)
	rec := doMultipart(t, r, "/v1/me/profile/avatar", "a.jpg", encodeJPEG(t, 8, 8),
		[]*http.Cookie{{Name: httpx.SessionCookieName, Value: sid}})
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), `"media_busy"`) {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}
