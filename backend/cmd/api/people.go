package main

import (
	"context"
	"errors"

	"github.com/anhtuta/friendfold/backend/internal/auth"
	"github.com/anhtuta/friendfold/backend/internal/friend"
	"github.com/anhtuta/friendfold/backend/internal/platform/blob"
	"github.com/anhtuta/friendfold/backend/internal/profile"
)

// friendPeople hydrates friend cards from profile + auth without friend
// selecting those tables.
type friendPeople struct {
	profiles   *profile.Store
	users      *auth.Store
	publicBase string
}

func (p friendPeople) ByUsername(ctx context.Context, username string) (friend.Person, error) {
	rec, err := p.profiles.ByUsername(ctx, username)
	if err != nil {
		return friend.Person{}, mapFriendPersonErr(err)
	}
	return p.personFrom(ctx, rec)
}

func (p friendPeople) ByIDs(ctx context.Context, ids []int64) (map[int64]friend.Person, error) {
	out := make(map[int64]friend.Person, len(ids))
	for _, id := range ids {
		rec, err := p.profiles.ByUserID(ctx, id)
		if err != nil {
			if errors.Is(err, profile.ErrNotFound) {
				continue
			}
			return nil, err
		}
		person, err := p.personFrom(ctx, rec)
		if err != nil {
			if errors.Is(err, friend.ErrNotFound) {
				continue
			}
			return nil, err
		}
		out[id] = person
	}
	return out, nil
}

func (p friendPeople) personFrom(ctx context.Context, rec profile.Record) (friend.Person, error) {
	u, err := p.users.ByID(ctx, rec.UserID)
	if err != nil {
		if errors.Is(err, auth.ErrNotFound) {
			return friend.Person{}, friend.ErrNotFound
		}
		return friend.Person{}, err
	}
	return friend.Person{
		ID:          rec.UserID,
		Username:    rec.Username,
		DisplayName: u.DisplayName,
		AvatarURL:   blob.PublicURL(p.publicBase, rec.AvatarObjectKey),
	}, nil
}

func mapFriendPersonErr(err error) error {
	if errors.Is(err, profile.ErrNotFound) {
		return friend.ErrNotFound
	}
	return err
}
