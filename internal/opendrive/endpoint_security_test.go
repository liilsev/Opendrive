package opendrive

import (
	"context"
	"errors"
	"net"
	"testing"
)

type staticEndpointResolver struct {
	ips []net.IPAddr
	err error
}

func (r staticEndpointResolver) LookupIPAddr(context.Context, string) ([]net.IPAddr, error) {
	return r.ips, r.err
}

func TestValidateRemoteEndpointRejectsUnsafeURLs(t *testing.T) {
	cases := []string{
		"file:///etc/passwd",
		"ftp://example.com/",
		"http://localhost/",
		"http://service.localhost/",
		"http://127.0.0.1/",
		"http://10.0.0.1/",\n\t\t"http://100.64.0.1/",\n\t\t"http://192.0.2.1/",\n\t\t"http://198.18.0.1/",\n\t\t"https://[2001:db8::1]/",
		"http://169.254.169.254/latest/meta-data/",
		"http://[::1]/",
		"http://user:pass@example.com/",
		"http://example.com/#fragment",
	}
	for _, raw := range cases {
		t.Run(raw, func(t *testing.T) {
			_, err := ValidateRemoteEndpoint(context.Background(), raw, nil)
			if !errors.Is(err, ErrUnsafeRemoteEndpoint) {
				t.Fatalf("expected unsafe endpoint error, got %v", err)
			}
		})
	}
}

func TestValidateRemoteEndpointAcceptsPublicDNS(t *testing.T) {
	resolver := staticEndpointResolver{ips: []net.IPAddr{{IP: net.ParseIP("8.8.8.8")}}}
	got, err := ValidateRemoteEndpoint(context.Background(), "https://storage.example/dav", resolver)
	if err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
	if got.URL.Host != "storage.example:443" || got.Port != "443" {
		t.Fatalf("unexpected normalized endpoint: %#v", got)
	}
	if len(got.IPs) != 1 || !got.IPs[0].Equal(net.ParseIP("8.8.8.8")) {
		t.Fatalf("unexpected pinned IPs: %#v", got.IPs)
	}
}

func TestValidateRemoteEndpointRejectsMixedPublicAndPrivateDNS(t *testing.T) {
	resolver := staticEndpointResolver{ips: []net.IPAddr{
		{IP: net.ParseIP("8.8.8.8")},
		{IP: net.ParseIP("192.168.1.10")},
	}}
	_, err := ValidateRemoteEndpoint(context.Background(), "https://storage.example/", resolver)
	if !errors.Is(err, ErrUnsafeRemoteEndpoint) {
		t.Fatalf("expected mixed DNS answer to be rejected, got %v", err)
	}
}

func TestValidateRemoteEndpointRejectsDNSFailure(t *testing.T) {
	resolver := staticEndpointResolver{err: errors.New("temporary DNS error")}
	_, err := ValidateRemoteEndpoint(context.Background(), "https://storage.example/", resolver)
	if !errors.Is(err, ErrUnsafeRemoteEndpoint) {
		t.Fatalf("expected DNS failure to fail closed, got %v", err)
	}
}

func TestValidateRemoteEndpointRejectsEmptyDNSAnswer(t *testing.T) {
	_, err := ValidateRemoteEndpoint(context.Background(), "https://storage.example/", staticEndpointResolver{})
	if !errors.Is(err, ErrNoPublicEndpointIPs) {
		t.Fatalf("expected empty DNS answer error, got %v", err)
	}
}
