package post

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/anhtuta/friendfold/backend/internal/platform/imaging/imagingtest"
)

var photoKeyRe = regexp.MustCompile(`^post/[0-9a-f]{32}/(feed|full)\.jpg$`)

// withExif inserts an APP1 Exif segment (an empty IFD) after the JPEG SOI.
func withExif(t *testing.T, jpeg []byte) []byte {
	t.Helper()
	if len(jpeg) < 2 || jpeg[0] != 0xFF || jpeg[1] != 0xD8 {
		t.Fatal("not a JPEG")
	}
	payload := append([]byte("Exif\x00\x00"), []byte("MM\x00\x2a\x00\x00\x00\x08\x00\x00")...)
	seg := []byte{0xFF, 0xE1, byte((len(payload) + 2) >> 8), byte(len(payload) + 2)}
	out := append([]byte{}, jpeg[:2]...)
	out = append(out, seg...)
	out = append(out, payload...)
	return append(out, jpeg[2:]...)
}

func (f *fixture) upload(t *testing.T, userID int64) Media {
	t.Helper()
	m, err := f.svc.UploadMedia(context.Background(), userID, imagingtest.JPEG(t, 40, 30))
	if err != nil {
		t.Fatalf("UploadMedia: %v", err)
	}
	return m
}

func TestUploadMediaStoresTwoSizesWithoutExif(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	raw := withExif(t, imagingtest.JPEG(t, 3000, 2000))
	if !bytes.Contains(raw, []byte("Exif\x00")) {
		t.Fatal("fixture has no EXIF")
	}
	m, err := f.svc.UploadMedia(context.Background(), author, raw)
	if err != nil {
		t.Fatalf("UploadMedia: %v", err)
	}
	if m.FeedWidth != 1080 || m.FeedHeight != 720 || m.FullWidth != 2048 || m.FullHeight != 1365 {
		t.Errorf("sizes = feed %dx%d full %dx%d", m.FeedWidth, m.FeedHeight, m.FullWidth, m.FullHeight)
	}
	if m.PostID != 0 || m.AuthorID != author || !m.CreatedAt.Equal(svcNow) {
		t.Errorf("media = %+v", m)
	}
	for _, key := range []string{m.FeedKey, m.FullKey} {
		if !photoKeyRe.MatchString(key) {
			t.Errorf("key %q does not match ADR 0011", key)
		}
		stored := f.blobs.get(key)
		if len(stored) == 0 {
			t.Fatalf("%s not stored", key)
		}
		if bytes.Contains(stored, []byte("Exif\x00")) {
			t.Errorf("%s still has EXIF", key)
		}
	}
	if m.Bytes != len(f.blobs.get(m.FeedKey))+len(f.blobs.get(m.FullKey)) {
		t.Errorf("bytes = %d", m.Bytes)
	}

	small := f.upload(t, author) // 40x30: never enlarged
	if small.FeedWidth != 40 || small.FullWidth != 40 || small.FeedHeight != 30 {
		t.Errorf("small sizes = %+v", small)
	}
}

func TestUploadMediaRejects(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture(t)
	tests := []struct {
		name   string
		userID int64
		raw    []byte
		want   error
	}{
		{"signed out", signedOut, imagingtest.JPEG(t, 4, 4), ErrUnauthenticated},
		{"empty", author, nil, ErrValidation},
		{"too large", author, make([]byte, MaxPhotoBytes+1), ErrTooLarge},
		{"not an image", author, []byte("hello, this is text"), ErrInvalidImage},
		{"gif", author, []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;"), ErrInvalidImage},
	}
	for _, tc := range tests {
		if _, err := f.svc.UploadMedia(ctx, tc.userID, tc.raw); !errors.Is(err, tc.want) {
			t.Errorf("%s: err = %v, want %v", tc.name, err, tc.want)
		}
	}
	if keys := f.blobs.keys(); len(keys) != 0 || f.repo.mediaCount() != 0 {
		t.Errorf("stored after rejects: %v, %d rows", keys, f.repo.mediaCount())
	}
}

func TestUploadMediaUnattachedLimit(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture(t)
	for i := range MaxUnattached {
		f.repo.media[int64(500+i)] = Media{ID: int64(500 + i), AuthorID: author, CreatedAt: svcNow.Add(-time.Hour)}
	}
	if _, err := f.svc.UploadMedia(ctx, author, imagingtest.JPEG(t, 4, 4)); !errors.Is(err, ErrMediaLimit) {
		t.Fatalf("21st err = %v, want ErrMediaLimit", err)
	}
	// Another user is not affected; photos older than 24 hours stop counting.
	f.upload(t, friendID)
	for i := range 5 {
		m := f.repo.media[int64(500+i)]
		m.CreatedAt = svcNow.Add(-UnattachedTTL)
		f.repo.media[m.ID] = m
	}
	f.upload(t, author)
}

func TestUploadMediaCleansUpAfterFailure(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	f := newFixture(t)
	f.blobs.failPut = "full.jpg"
	_, err := f.svc.UploadMedia(ctx, author, imagingtest.JPEG(t, 4, 4))
	if err == nil {
		t.Fatal("upload succeeded with a failing store")
	}
	if strings.Contains(err.Error(), "post/") || regexp.MustCompile(`[0-9a-f]{32}`).MatchString(err.Error()) {
		t.Errorf("error leaks the photo key: %v", err)
	}
	if keys := f.blobs.keys(); len(keys) != 0 || f.repo.mediaCount() != 0 {
		t.Errorf("left behind: %v, %d rows", keys, f.repo.mediaCount())
	}

	f = newFixture(t)
	f.repo.insertMediaErr = errors.New("db down")
	if _, err := f.svc.UploadMedia(ctx, author, imagingtest.JPEG(t, 4, 4)); err == nil {
		t.Fatal("upload succeeded with a failing database")
	}
	if keys := f.blobs.keys(); len(keys) != 0 {
		t.Errorf("files left after insert failed: %v", keys)
	}
}

func TestCreateWithPhotos(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture(t)
	a, b, c := f.upload(t, author), f.upload(t, author), f.upload(t, author)

	p, err := f.svc.Create(ctx, author, CreateInput{Body: "trip", MediaIDs: []int64{c.ID, a.ID, b.ID}})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got := photoIDs(p.Photos); fmt.Sprint(got) != fmt.Sprint([]int64{c.ID, a.ID, b.ID}) {
		t.Errorf("order = %v", got)
	}
	got, err := f.svc.Get(ctx, author, p.ID, "")
	if err != nil || fmt.Sprint(photoIDs(got.Photos)) != fmt.Sprint(photoIDs(p.Photos)) {
		t.Errorf("Get photos = %v, %v", photoIDs(got.Photos), err)
	}
	page, err := f.svc.ListByAuthor(ctx, author, "minh", "", 10, "")
	if err != nil || len(page.Items) != 1 || len(page.Items[0].Photos) != 3 {
		t.Errorf("timeline = %+v, %v", page, err)
	}

	// Photo-only post.
	d := f.upload(t, author)
	only, err := f.svc.Create(ctx, author, CreateInput{Body: "  ", MediaIDs: []int64{d.ID}})
	if err != nil || only.Body != "" || len(only.Photos) != 1 {
		t.Fatalf("photo-only = %+v, %v", only, err)
	}
	// Its text can be cleared again; a text post's cannot.
	empty := ""
	if _, err := f.svc.Update(ctx, author, only.ID, PatchInput{Body: &empty}); err != nil {
		t.Errorf("clear photo post body: %v", err)
	}
	text := f.create(t, "words", "public")
	if _, err := f.svc.Update(ctx, author, text.ID, PatchInput{Body: &empty}); !errors.Is(err, ErrValidation) {
		t.Errorf("clear text post body err = %v", err)
	}
	upd, err := f.svc.Update(ctx, author, p.ID, PatchInput{Body: ptr("trip!")})
	if err != nil || len(upd.Photos) != 3 {
		t.Errorf("edit keeps photos = %+v, %v", upd.Photos, err)
	}
}

func TestCreatePhotoValidation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture(t)
	eleven := make([]int64, 11)
	for i := range eleven {
		eleven[i] = f.upload(t, author).ID
	}
	ten := eleven[:10]
	for _, tc := range []struct {
		name string
		ids  []int64
	}{
		{"11 photos", eleven},
		{"repeated photo", []int64{ten[0], ten[0]}},
		{"zero id", []int64{0}},
	} {
		if _, err := f.svc.Create(ctx, author, CreateInput{Body: "x", MediaIDs: tc.ids}); !errors.Is(err, ErrValidation) {
			t.Errorf("%s: err = %v, want validation", tc.name, err)
		}
	}
	if _, err := f.svc.Create(ctx, author, CreateInput{Body: ""}); !errors.Is(err, ErrValidation) {
		t.Errorf("empty post err = %v", err)
	}
	p, err := f.svc.Create(ctx, author, CreateInput{MediaIDs: ten})
	if err != nil || len(p.Photos) != 10 {
		t.Fatalf("10 photos = %d, %v", len(p.Photos), err)
	}
}

func TestCreateInvalidMediaSavesNothing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture(t)
	used := f.upload(t, author)
	f.create(t, "x", "public") // one post that is not under test
	if _, err := f.svc.Create(ctx, author, CreateInput{Body: "x", MediaIDs: []int64{used.ID}}); err != nil {
		t.Fatal(err)
	}
	theirs := f.upload(t, friendID)
	old := f.upload(t, author)
	m := f.repo.media[old.ID]
	m.CreatedAt = svcNow.Add(-UnattachedTTL)
	f.repo.media[old.ID] = m
	fresh := f.upload(t, author)

	before := len(f.repo.posts)
	for _, tc := range []struct {
		name string
		id   int64
	}{
		{"already used", used.ID},
		{"another user's", theirs.ID},
		{"24 hours old", old.ID},
		{"unknown", 999999},
	} {
		_, err := f.svc.Create(ctx, author, CreateInput{Body: "x", MediaIDs: []int64{fresh.ID, tc.id}})
		if !errors.Is(err, ErrInvalidMedia) {
			t.Errorf("%s: err = %v, want ErrInvalidMedia", tc.name, err)
		}
	}
	if len(f.repo.posts) != before {
		t.Errorf("posts saved: %d, want %d", len(f.repo.posts), before)
	}
	if f.repo.media[fresh.ID].PostID != 0 {
		t.Error("the valid photo was attached by a failed create")
	}
}

func TestRemoveMedia(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture(t)
	draft := f.upload(t, author)
	attached := f.upload(t, author)
	if _, err := f.svc.Create(ctx, author, CreateInput{MediaIDs: []int64{attached.ID}}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		userID int64
		id     int64
		want   error
	}{
		{"signed out", signedOut, draft.ID, ErrUnauthenticated},
		{"another user", friendID, draft.ID, ErrNotFound},
		{"attached", author, attached.ID, ErrNotFound},
		{"unknown", author, 999999, ErrNotFound},
	} {
		if err := f.svc.RemoveMedia(ctx, tc.userID, tc.id); !errors.Is(err, tc.want) {
			t.Errorf("%s: err = %v, want %v", tc.name, err, tc.want)
		}
	}
	if err := f.svc.RemoveMedia(ctx, author, draft.ID); err != nil {
		t.Fatal(err)
	}
	if f.blobs.get(draft.FeedKey) != nil || f.blobs.get(draft.FullKey) != nil {
		t.Error("draft files remain")
	}
	if f.blobs.get(attached.FeedKey) == nil {
		t.Error("attached photo's files were deleted")
	}
}

func TestDeletePostRemovesPhotoFiles(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture(t)
	var logs bytes.Buffer
	f.svc.logger = slog.New(slog.NewTextHandler(&logs, nil))
	a, b := f.upload(t, author), f.upload(t, author)
	p, err := f.svc.Create(ctx, author, CreateInput{MediaIDs: []int64{a.ID, b.ID}})
	if err != nil {
		t.Fatal(err)
	}
	// b's full file cannot be deleted: its row stays for a cleanup job.
	f.blobs.failDelete = b.FullKey
	if err := f.svc.Delete(ctx, author, p.ID); err != nil {
		t.Fatalf("Delete = %v, want success", err)
	}
	if got := f.blobs.keys(); fmt.Sprint(got) != fmt.Sprint([]string{b.FullKey}) {
		t.Errorf("files left = %v, want only the failed one", got)
	}
	if _, ok := f.repo.media[a.ID]; ok {
		t.Error("a's row kept after its files were deleted")
	}
	if _, ok := f.repo.media[b.ID]; !ok {
		t.Error("b's row deleted although a file remains")
	}
	token := strings.Split(b.FullKey, "/")[1]
	if !strings.Contains(logs.String(), "post media file delete") || strings.Contains(logs.String(), token) {
		t.Errorf("logs should report the failure without the key:\n%s", logs.String())
	}
	if _, err := f.svc.Get(ctx, author, p.ID, ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get after delete err = %v", err)
	}
}

func TestUploadMediaRateLimit(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	lim := &recLimiter{}
	f.svc.limiter = lim
	f.upload(t, author)
	if err := f.svc.RemoveMedia(context.Background(), author, 424242); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	want := []string{"rate:post:media:1 60 1h0m0s", "rate:post:mediadelete:1 60 15m0s"}
	if got := lim.calls; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("limits = %v, want %v", got, want)
	}
}

func photoIDs(ms []Media) []int64 {
	out := make([]int64, 0, len(ms))
	for _, m := range ms {
		out = append(out, m.ID)
	}
	return out
}

func ptr(s string) *string { return &s }
