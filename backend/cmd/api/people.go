package main

import (
	"context"
	"errors"

	"github.com/anhtuta/friendfold/backend/internal/auth"
	"github.com/anhtuta/friendfold/backend/internal/friend"
	"github.com/anhtuta/friendfold/backend/internal/platform/blob"
	"github.com/anhtuta/friendfold/backend/internal/post"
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

// ByIDs makes two queries however many people are asked for. IDs without a
// profile or a live account are left out.
func (p friendPeople) ByIDs(ctx context.Context, ids []int64) (map[int64]friend.Person, error) {
	recs, err := p.profiles.ByUserIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	names, err := p.users.DisplayNames(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]friend.Person, len(recs))
	for id, rec := range recs {
		if name, ok := names[id]; ok {
			out[id] = p.person(rec, name)
		}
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
	return p.person(rec, u.DisplayName), nil
}

func (p friendPeople) person(rec profile.Record, displayName string) friend.Person {
	return friend.Person{
		ID:          rec.UserID,
		Username:    rec.Username,
		DisplayName: displayName,
		AvatarURL:   blob.PublicURL(p.publicBase, rec.AvatarObjectKey),
	}
}

func mapFriendPersonErr(err error) error {
	if errors.Is(err, profile.ErrNotFound) {
		return friend.ErrNotFound
	}
	return err
}

// postPeople adapts friendPeople to the post module's author cards. A user
// with no username still resolves (Username ""), so post can ask them to
// choose one before posting.
type postPeople struct {
	people friendPeople
}

func (p postPeople) ByUsername(ctx context.Context, username string) (post.Person, error) {
	person, err := p.people.ByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, friend.ErrNotFound) {
			return post.Person{}, post.ErrNotFound
		}
		return post.Person{}, err
	}
	return post.Person(person), nil
}

func (p postPeople) ByIDs(ctx context.Context, ids []int64) (map[int64]post.Person, error) {
	found, err := p.people.ByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]post.Person, len(found))
	for id, person := range found {
		out[id] = post.Person(person)
	}
	return out, nil
}
