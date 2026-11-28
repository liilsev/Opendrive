package gowebdav

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestRequestContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	client := NewClient("https://example.invalid/dav", "user", "password")
	client.SetHTTPClient(&http.Client{})

	_, err := client.reqContext(ctx, http.MethodOptions, "/", nil, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("request error = %v, want context.Canceled", err)
	}
}
