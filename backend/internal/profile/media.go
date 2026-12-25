package profile

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"

	"github.com/anhtuta/friendfold/backend/internal/platform/blob"
	"github.com/anhtuta/friendfold/backend/internal/platform/imaging"
)

const (
	avatarMaxBytes = 5 << 20
	coverMaxBytes  = 10 << 20
	multipartSlack = 64 << 10
	avatarMaxLong  = 1024
	coverMaxLong   = 2048
)

// UploadImage transcodes file bytes and stores them as the owner's avatar or cover.
func (s *Service) UploadImage(ctx context.Context, userID int64, ip, kind string, raw []byte) (Me, error) {
	maxLong, maxBytes, limit := kindLimits(kind)
	if maxLong == 0 {
		return Me{}, ValidationError{Msg: "unknown media kind"}
	}
	if len(raw) == 0 {
		return Me{}, ValidationError{Msg: "file is required"}
	}
	if len(raw) > maxBytes {
		return Me{}, ErrTooLarge
	}
	if err := s.hitUserLimit(ctx, kind, userID, ip, limit); err != nil {
		return Me{}, err
	}
	if s.blobs == nil || s.ids == nil || s.images == nil {
		return Me{}, fmt.Errorf("profile media: store is not configured")
	}

	acct, err := s.accounts.ByID(ctx, userID)
	if err != nil {
		return Me{}, err
	}
	now := s.now().UTC()
	rec, err := s.repo.Upsert(ctx, userID, now)
	if err != nil {
		return Me{}, err
	}

	tc, err := s.transcode(ctx, raw, maxLong)
	if err != nil {
		return Me{}, err
	}
	oid, err := s.ids.Next(ctx)
	if err != nil {
		return Me{}, fmt.Errorf("profile media id: %w", err)
	}
	key := "profile/" + strconv.FormatInt(userID, 10) + "/" + kind + "/" + strconv.FormatInt(oid, 10) + ".jpg"
	if err := s.blobs.Put(ctx, key, "image/jpeg", bytes.NewReader(tc.JPEG)); err != nil {
		return Me{}, fmt.Errorf("profile media put: %w", err)
	}
	if err := s.repo.InsertMedia(ctx, Media{
		ID:        oid,
		UserID:    userID,
		Kind:      kind,
		ObjectKey: key,
		MIME:      "image/jpeg",
		Bytes:     len(tc.JPEG),
		Width:     tc.Width,
		Height:    tc.Height,
		CreatedAt: now,
	}); err != nil {
		_ = s.blobs.Delete(ctx, key)
		return Me{}, err
	}

	prev := rec.AvatarObjectKey
	if kind == KindCover {
		prev = rec.CoverObjectKey
		rec, err = s.repo.SetCover(ctx, userID, key, now)
	} else {
		rec, err = s.repo.SetAvatar(ctx, userID, key, now)
	}
	if err != nil {
		return Me{}, err
	}
	if prev != "" && prev != key {
		if err := s.blobs.Delete(ctx, prev); err != nil && !errors.Is(err, blob.ErrNotFound) {
			s.logger.Error("profile media delete previous",
				slog.Int64("user_id", userID),
				slog.String("kind", kind),
				slog.String("error", err.Error()),
			)
		}
	}
	s.logger.Info("profile media stored",
		slog.Int64("user_id", userID),
		slog.String("kind", kind),
		slog.Int("bytes", len(tc.JPEG)),
	)
	s.cache.invalidate(ctx, userID, rec.Username)
	return s.toMe(acct, rec), nil
}

// DeleteImage clears avatar or cover and removes the previous object.
func (s *Service) DeleteImage(ctx context.Context, userID int64, ip, kind string) (Me, error) {
	_, _, limit := kindLimits(kind)
	if limit == 0 {
		return Me{}, ValidationError{Msg: "unknown media kind"}
	}
	if err := s.hitUserLimit(ctx, kind, userID, ip, limit); err != nil {
		return Me{}, err
	}
	acct, err := s.accounts.ByID(ctx, userID)
	if err != nil {
		return Me{}, err
	}
	now := s.now().UTC()
	rec, err := s.repo.Upsert(ctx, userID, now)
	if err != nil {
		return Me{}, err
	}
	prev := rec.AvatarObjectKey
	if kind == KindCover {
		prev = rec.CoverObjectKey
		rec, err = s.repo.SetCover(ctx, userID, "", now)
	} else {
		rec, err = s.repo.SetAvatar(ctx, userID, "", now)
	}
	if err != nil {
		return Me{}, err
	}
	if prev != "" && s.blobs != nil {
		if err := s.blobs.Delete(ctx, prev); err != nil && !errors.Is(err, blob.ErrNotFound) {
			s.logger.Error("profile media delete previous",
				slog.Int64("user_id", userID),
				slog.String("kind", kind),
				slog.String("error", err.Error()),
			)
		}
	}
	s.cache.invalidate(ctx, userID, rec.Username)
	return s.toMe(acct, rec), nil
}

// OpenObject streams a stored JPEG. Invalid or missing keys are ErrNotFound.
func (s *Service) OpenObject(ctx context.Context, key string) (io.ReadCloser, string, error) {
	if err := blob.ValidateKey(key); err != nil {
		return nil, "", ErrNotFound
	}
	if s.blobs == nil {
		return nil, "", ErrNotFound
	}
	rc, ct, err := s.blobs.Get(ctx, key)
	if err != nil {
		if errors.Is(err, blob.ErrNotFound) || errors.Is(err, blob.ErrInvalidKey) {
			return nil, "", ErrNotFound
		}
		// Storage errors often name the file; post photo keys must not
		// reach the logs (ADR 0011), so the key is replaced, not wrapped.
		return nil, "", fmt.Errorf("profile media get: %s", strings.ReplaceAll(err.Error(), key, "[key]"))
	}
	return rc, ct, nil
}

// transcode runs in the shared imaging slots. It returns ErrMediaBusy when no
// slot frees up in time, and stops waiting if ctx ends.
func (s *Service) transcode(ctx context.Context, raw []byte, maxLong int) (imaging.Output, error) {
	outs, err := s.images.Process(ctx, raw, maxLong)
	switch {
	case errors.Is(err, imaging.ErrBusy):
		return imaging.Output{}, ErrMediaBusy
	case errors.Is(err, imaging.ErrInvalidImage):
		return imaging.Output{}, fmt.Errorf("%w", ErrInvalidImage)
	case err != nil:
		return imaging.Output{}, fmt.Errorf("profile transcode: %w", err)
	}
	return outs[0], nil
}

func kindLimits(kind string) (maxLong, maxBytes, limit int) {
	switch kind {
	case KindAvatar:
		return avatarMaxLong, avatarMaxBytes, avatarLimit
	case KindCover:
		return coverMaxLong, coverMaxBytes, coverLimit
	default:
		return 0, 0, 0
	}
}
