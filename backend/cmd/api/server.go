package main

import (
	"net/http"
	"time"
)

// newServer bounds how long a client can hold a connection. Uploads need more
// time, so httpx.ReadUpload extends the read and write limits for its request.
func newServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		// Headers and body. JSON bodies are at most 64 KiB.
		ReadTimeout: 15 * time.Second,
		// From the end of the headers to the end of the response, so it also
		// covers reading the body and sending an image to a slow client.
		WriteTimeout: 60 * time.Second,
		// Between requests on a kept-alive connection.
		IdleTimeout: 120 * time.Second,
	}
}
