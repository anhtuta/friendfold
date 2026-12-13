package post

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/anhtuta/friendfold/backend/internal/platform/blob"
	"github.com/anhtuta/friendfold/backend/internal/platform/imaging"
)

const (
	mediaUploadLimit = 60 // per hour
	mediaDeleteLimit = 60 // per shortWindow
)

// blobStore is the part of blob.Store this module uses.
type blobStore interface {
	Put(ctx context.Context, key, contentType string, r io.Reader) error
	Delete(ctx context.Context, key string) error
}

// imageProcessor is *imaging.Processor, shared with profiles in cmd/api.
type imageProcessor interface {
	Process(ctx context.Context, raw []byte, maxLongs ...int) ([]imaging.Output, error)
}

// WithMedia enables photos. publicBase is MEDIA_PUBLIC_BASE_URL.
func (s *Service) WithMedia(blobs blobStore, images imageProcessor, publicBase string) *Service {
	s.blobs = blobs
	s.images = images
	s.publicBase = publicBase
	return s
}

// PhotoURL is the public address of a stored photo file (ADR 0011).
func (s *Service) PhotoURL(key string) string {
	return blob.PublicURL(s.publicBase, key)
}

// UploadMedia stores one photo in two sizes, not yet attached to a post.
func (s *Service) UploadMedia(ctx context.Context, authorID int64, raw []byte) (Media, error) {
	if authorID == 0 {
		return Media{}, ErrUnauthenticated
	}
	if len(raw) == 0 {
		return Media{}, ValidationError{Msg: "file is required"}
	}
	if len(raw) > MaxPhotoBytes {
		return Media{}, ErrTooLarge
	}
	if s.blobs == nil || s.images == nil {
		return Media{}, errMediaDisabled
	}
	if err := s.hit(ctx, "media", authorID, mediaUploadLimit, oneHour); err != nil {
		return Media{}, err
	}
	now := s.now().UTC()
	// Two uploads at the same moment can both pass this check, so the limit
	// can be passed by a few photos. It bounds abuse; it is not exact.
	n, err := s.repo.CountRecentUnattached(ctx, authorID, now.Add(-UnattachedTTL))
	if err != nil {
		return Media{}, err
	}
	if n >= MaxUnattached {
		return Media{}, ErrMediaLimit
	}

	outs, err := s.images.Process(ctx, raw, FeedLongEdge, FullLongEdge)
	switch {
	case errors.Is(err, imaging.ErrBusy):
		return Media{}, ErrMediaBusy
	case errors.Is(err, imaging.ErrInvalidImage):
		return Media{}, ErrInvalidImage
	case err != nil:
		return Media{}, fmt.Errorf("post transcode: %w", err)
	}
	feed, full := outs[0], outs[1]

	token, err := s.newToken()
	if err != nil {
		return Media{}, fmt.Errorf("post media token: %w", err)
	}
	m := Media{
		AuthorID:   authorID,
		FeedKey:    "post/" + token + "/feed.jpg",
		FeedWidth:  feed.Width,
		FeedHeight: feed.Height,
		FullKey:    "post/" + token + "/full.jpg",
		FullWidth:  full.Width,
		FullHeight: full.Height,
		Bytes:      len(feed.JPEG) + len(full.JPEG),
		CreatedAt:  now,
	}
	if m.ID, err = s.ids.Next(ctx); err != nil {
		return Media{}, fmt.Errorf("post media id: %w", err)
	}

	// Store both files, then the row. On any failure, delete what was stored.
	var stored []string
	cleanup := func() { s.deleteFiles(ctx, authorID, stored...) }
	for _, f := range []struct {
		key  string
		jpeg []byte
	}{{m.FeedKey, feed.JPEG}, {m.FullKey, full.JPEG}} {
		if err := s.blobs.Put(ctx, f.key, "image/jpeg", bytes.NewReader(f.jpeg)); err != nil {
			cleanup()
			return Media{}, fmt.Errorf("post media put: %w", redactKeys(err, f.key))
		}
		stored = append(stored, f.key)
	}
	saved, err := s.repo.InsertMedia(ctx, m)
	if err != nil {
		cleanup()
		return Media{}, err
	}
	// Never log the keys: anyone who has one can open the photo.
	s.logger.Info("post media stored",
		slog.Int64("user_id", authorID),
		slog.Int64("media_id", saved.ID),
		slog.Int("bytes", saved.Bytes),
	)
	return saved, nil
}

// RemoveMedia deletes the author's unattached photo and its files. A photo
// that is attached, someone else's, or missing is ErrNotFound.
func (s *Service) RemoveMedia(ctx context.Context, authorID, id int64) error {
	if authorID == 0 {
		return ErrUnauthenticated
	}
	if err := s.hit(ctx, "mediadelete", authorID, mediaDeleteLimit, shortWindow); err != nil {
		return err
	}
	// The row goes first: a photo being attached at the same moment is then
	// either attached (no row here) or removed (the attach fails), never both.
	m, err := s.repo.DeleteUnattachedMedia(ctx, id, authorID)
	if err != nil {
		return err
	}
	s.deleteFiles(ctx, authorID, m.FeedKey, m.FullKey)
	return nil
}

// withPhotos loads photos for posts in one query.
func (s *Service) withPhotos(ctx context.Context, posts []Post) error {
	if len(posts) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(posts))
	for _, p := range posts {
		ids = append(ids, p.ID)
	}
	byPost, err := s.repo.MediaForPosts(ctx, ids)
	if err != nil {
		return err
	}
	for i := range posts {
		posts[i].Photos = byPost[posts[i].ID]
	}
	return nil
}

// deletePostFiles removes a deleted post's files, then their rows. A row
// whose files could not be deleted is kept for a later cleanup job. Errors
// are logged, never returned: the post is already deleted.
func (s *Service) deletePostFiles(ctx context.Context, p Post) {
	byPost, err := s.repo.MediaForPosts(ctx, []int64{p.ID})
	if err != nil {
		s.logMediaErr("post media list for delete", p.AuthorID, p.ID, err)
		return
	}
	for _, m := range byPost[p.ID] {
		if s.blobs == nil || !s.deleteFiles(ctx, p.AuthorID, m.FeedKey, m.FullKey) {
			continue
		}
		if err := s.repo.DeleteMediaRow(ctx, m.ID); err != nil {
			s.logMediaErr("post media row delete", p.AuthorID, m.ID, err)
		}
	}
}

// deleteFiles deletes keys, treating a missing file as deleted. It reports
// whether every file is gone.
func (s *Service) deleteFiles(ctx context.Context, userID int64, keys ...string) bool {
	ok := true
	for _, key := range keys {
		if err := s.blobs.Delete(ctx, key); err != nil && !errors.Is(err, blob.ErrNotFound) {
			ok = false
			s.logger.Error("post media file delete",
				slog.Int64("user_id", userID),
				slog.String("error", redactKeys(err, key).Error()),
			)
		}
	}
	return ok
}

func (s *Service) logMediaErr(msg string, userID, id int64, err error) {
	s.logger.Error(msg,
		slog.Int64("user_id", userID),
		slog.Int64("id", id),
		slog.String("error", err.Error()),
	)
}

// redactKeys hides photo keys in a storage error, which often names the
// file. The result does not wrap err, so nothing below it can leak a key.
func redactKeys(err error, keys ...string) error {
	msg := err.Error()
	for _, key := range keys {
		msg = strings.ReplaceAll(msg, key, "[photo key]")
		if parts := strings.Split(key, "/"); len(parts) == 3 {
			msg = strings.ReplaceAll(msg, parts[1], "[photo token]")
		}
	}
	return errors.New(msg)
}

// newPhotoToken is 16 random bytes as 32 hex characters (ADR 0011).
func newPhotoToken() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
