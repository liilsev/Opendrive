package gowebdav

import (
	"net/http"
	"testing"
)

func TestSetHTTPClient(t *testing.T) {
	client := &http.Client{Timeout: 17}
	c := NewClient("https://example.com/dav", "user", "password")

	c.SetHTTPClient(client)

	if c.c != client {
		t.Fatal("SetHTTPClient did not install the supplied client")
	}
	if c.c.Timeout != 17 {
		t.Fatalf("client timeout = %v, want 17", c.c.Timeout)
	}
}
