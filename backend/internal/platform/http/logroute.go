package httpx

import "regexp"

// postPhotoPath matches GET /v1/media/post/{token}/... . Anyone who has a
// post photo's token can open it (ADR 0011), so logs never record it.
var postPhotoPath = regexp.MustCompile(`^(/v1/media/post/)[^/]*`)

// logRoute is the request path as logs record it, with post photo tokens
// replaced by {token}.
func logRoute(path string) string {
	return postPhotoPath.ReplaceAllString(path, "${1}{token}")
}
