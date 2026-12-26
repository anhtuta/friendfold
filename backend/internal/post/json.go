package post

import (
	"strconv"
	"time"

	"github.com/anhtuta/friendfold/backend/internal/platform/blob"
)

type personJSON struct {
	ID          string  `json:"id"`
	Username    string  `json:"username"`
	DisplayName string  `json:"displayName"`
	AvatarURL   *string `json:"avatarUrl"`
}

type postJSON struct {
	ID           string      `json:"id"`
	Author       personJSON  `json:"author"`
	Body         string      `json:"body"`
	Privacy      string      `json:"privacy"`
	CreatedAt    string      `json:"createdAt"`
	EditedAt     *string     `json:"editedAt"`
	Photos       []photoJSON `json:"photos"`
	LikeCount    int         `json:"likeCount"`
	LikedByMe    bool        `json:"likedByMe"`
	CommentCount int         `json:"commentCount"`
}

type photoSizeJSON struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type photoJSON struct {
	ID   string        `json:"id"`
	Feed photoSizeJSON `json:"feed"`
	Full photoSizeJSON `json:"full"`
}

// PageJSON is the PostList response.
type PageJSON struct {
	Items      []postJSON `json:"items"`
	NextCursor *string    `json:"nextCursor"`
}

// NewPageJSON builds the PostList response. Every endpoint that lists posts
// uses it, so a post looks the same everywhere. publicBase is the public
// address of stored photos.
func NewPageJSON(page Page, publicBase string) PageJSON {
	items := make([]postJSON, 0, len(page.Items))
	for _, p := range page.Items {
		items = append(items, newPostJSON(p, publicBase))
	}
	return PageJSON{Items: items, NextCursor: strPtr(page.NextCursor)}
}

func newPostJSON(p Post, publicBase string) postJSON {
	out := postJSON{
		ID: strconv.FormatInt(p.ID, 10),
		Author: personJSON{
			ID:          strconv.FormatInt(p.Author.ID, 10),
			Username:    p.Author.Username,
			DisplayName: p.Author.DisplayName,
			AvatarURL:   strPtr(p.Author.AvatarURL),
		},
		Body:         p.Body,
		Privacy:      APIPrivacy(p.Privacy),
		CreatedAt:    p.CreatedAt.UTC().Format(time.RFC3339),
		Photos:       make([]photoJSON, 0, len(p.Photos)),
		LikeCount:    p.Likes.Count,
		LikedByMe:    p.Likes.ByMe,
		CommentCount: p.Comments,
	}
	if !p.EditedAt.IsZero() {
		out.EditedAt = strPtr(p.EditedAt.UTC().Format(time.RFC3339))
	}
	for _, m := range p.Photos {
		out.Photos = append(out.Photos, newPhotoJSON(m, publicBase))
	}
	return out
}

// newPhotoJSON links to the public address of both files (ADR 0011).
func newPhotoJSON(m Media, publicBase string) photoJSON {
	return photoJSON{
		ID:   strconv.FormatInt(m.ID, 10),
		Feed: photoSizeJSON{URL: blob.PublicURL(publicBase, m.FeedKey), Width: m.FeedWidth, Height: m.FeedHeight},
		Full: photoSizeJSON{URL: blob.PublicURL(publicBase, m.FullKey), Width: m.FullWidth, Height: m.FullHeight},
	}
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
