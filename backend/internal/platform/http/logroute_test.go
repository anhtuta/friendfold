package httpx

import "testing"

func TestLogRouteHidesPostPhotoTokens(t *testing.T) {
	t.Parallel()
	tests := map[string]string{
		"/v1/media/post/0123456789abcdef0123456789abcdef/feed.jpg": "/v1/media/post/{token}/feed.jpg",
		"/v1/media/post/anything":                                  "/v1/media/post/{token}",
		"/v1/media/profile/1/avatar/2.jpg":                         "/v1/media/profile/1/avatar/2.jpg",
		"/v1/posts/123":                                            "/v1/posts/123",
		"/v1/post-media/123":                                       "/v1/post-media/123",
	}
	for in, want := range tests {
		if got := logRoute(in); got != want {
			t.Errorf("logRoute(%q) = %q, want %q", in, got, want)
		}
	}
}
