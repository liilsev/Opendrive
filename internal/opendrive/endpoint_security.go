package opendrive

import (
	"context"
	"errors"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var (
	ErrUnsafeRemoteEndpoint = errors.New("unsafe remote endpoint")
	ErrNoPublicEndpointIPs   = errors.New("remote endpoint has no public IP addresses")
)

// EndpointResolver is injectable so endpoint validation can be tested without
// depending on external DNS.
type EndpointResolver interface {
	LookupIPAddr(context.Context, string) ([]net.IPAddr, error)
}

type netEndpointResolver struct{}

func (netEndpointResolver) LookupIPAddr(ctx context.Context, host string) ([]net.IPAddr, error) {
	return net.DefaultResolver.LookupIPAddr(ctx, host)
}

// ValidatedEndpoint contains the exact public addresses resolved during
// validation. Call DialContext rather than resolving the hostname again; this
// pins the connection to the checked addresses and prevents DNS rebinding.
type ValidatedEndpoint struct {
	URL  *url.URL
	Host string
	IPs  []net.IP
	Port string
}

// ValidateRemoteEndpoint permits public HTTP(S) endpoints only. Private,
// loopback, link-local, multicast, unspecified and non-global addresses are
// rejected. Every resolved address must be public to avoid mixed-answer bypass.
func ValidateRemoteEndpoint(ctx context.Context, raw string, resolver EndpointResolver) (*ValidatedEndpoint, error) {
	if resolver == nil {
		resolver = netEndpointResolver{}
	}
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u == nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return nil, ErrUnsafeRemoteEndpoint
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return nil, ErrUnsafeRemoteEndpoint
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return nil, ErrUnsafeRemoteEndpoint
	}
	port := u.Port()
	if port == "" {
		if u.Scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return nil, ErrUnsafeRemoteEndpoint
	}

	var ips []net.IP
	if literal := net.ParseIP(host); literal != nil {
		ips = []net.IP{literal}
	} else {
		answers, lookupErr := resolver.LookupIPAddr(ctx, host)
		if lookupErr != nil {
			return nil, fmt.Errorf("%w: DNS lookup failed", ErrUnsafeRemoteEndpoint)
		}
		for _, answer := range answers {
			ips = append(ips, answer.IP)
		}
	}
	if len(ips) == 0 {
		return nil, ErrNoPublicEndpointIPs
	}
	for _, ip := range ips {
		if !isPublicEndpointIP(ip) {
			return nil, ErrUnsafeRemoteEndpoint
		}
	}
	u.Host = net.JoinHostPort(host, port)
	return &ValidatedEndpoint{URL: u, Host: host, IPs: ips, Port: port}, nil
}

// NewPinnedHTTPClient builds a client that uses only the IPs captured during
// validation. It deliberately disables proxy inheritance and automatic redirects:
// a proxy would bypass the pinned dialer, while redirects require revalidation.
func NewPinnedHTTPClient(endpoint *ValidatedEndpoint, timeout time.Duration) (*http.Client, error) {
	if endpoint == nil || endpoint.URL == nil || endpoint.Host == "" || len(endpoint.IPs) == 0 || endpoint.Port == "" {
		return nil, ErrUnsafeRemoteEndpoint
	}
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	transport := &http.Transport{
		Proxy:                 nil,
		DialContext:           endpoint.DialContext,
		TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12},
		MaxIdleConns:          16,
		MaxIdleConnsPerHost:   4,
		MaxConnsPerHost:       8,
		IdleConnTimeout:       60 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 20 * time.Second,
		ExpectContinueTimeout: time.Second,
	}
	return &http.Client{
		Transport: transport,
		Timeout:   timeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}, nil
}

// DialContext connects only to addresses checked by ValidateRemoteEndpoint.
// The URL hostname remains unchanged for TLS SNI and certificate validation.
func (e *ValidatedEndpoint) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	if e == nil || len(e.IPs) == 0 || e.Port == "" {
		return nil, ErrUnsafeRemoteEndpoint
	}
	host, port, err := net.SplitHostPort(address)
	if err != nil || port != e.Port || !strings.EqualFold(strings.TrimSuffix(host, "."), e.Host) {
		return nil, ErrUnsafeRemoteEndpoint
	}
	dialer := net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	var lastErr error
	for _, ip := range e.IPs {
		conn, dialErr := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), e.Port))
		if dialErr == nil {
			return conn, nil
		}
		lastErr = dialErr
	}
	if lastErr == nil {
		lastErr = ErrNoPublicEndpointIPs
	}
	return nil, lastErr
}
