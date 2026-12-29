// Package access decides which HTTP requests the management API and web UI
// answer: the Host they were addressed to, the Origin of WebSocket handshakes,
// and whether they were made directly on this machine.
package access

import (
	"net"
	"net/http"
	"net/url"
	"strings"
)

// Policy holds the host names this instance answers to, besides localhost and
// IP addresses.
type Policy struct {
	hosts map[string]bool
}

// NewPolicy builds the policy from the listen address (its host, when it is a
// name) and the names configured in app.allowed_hosts.
func NewPolicy(listen string, allowedHosts []string) Policy {
	p := Policy{hosts: map[string]bool{"localhost": true}}
	if host := hostname(listen); host != "" {
		p.hosts[host] = true
	}
	for _, h := range allowedHosts {
		if host := hostname(h); host != "" {
			p.hosts[host] = true
		}
	}
	return p
}

// HostAllowed reports whether a request's Host header names this instance. A
// browser that sends an IP address really connected to that address, so IP
// literals are accepted; a DNS name says nothing about where it resolves and has
// to be known. An empty Host only comes from non-browser clients.
func (p Policy) HostAllowed(hostport string) bool {
	if hostport == "" {
		return true
	}
	if strings.ContainsAny(hostport, "@/\\") {
		return false // not a host[:port] at all
	}
	host := hostname(hostport)
	if p.hosts[host] {
		return true
	}
	ip, _, _ := strings.Cut(host, "%")
	return net.ParseIP(ip) != nil
}

// OriginAllowed reports whether a WebSocket handshake comes from this
// instance's own pages. Browsers do not apply the same-origin policy to
// WebSockets, so the server has to. Requests without an Origin (the CLI) pass.
func (p Policy) OriginAllowed(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return false
	}
	if strings.EqualFold(u.Host, r.Host) {
		return true
	}
	// Behind a reverse proxy that rewrites Host, the public name has to be
	// configured. localhost is not enough here: it would admit any local site.
	// Only the name is compared: the proxy usually terminates TLS, so the public
	// scheme and port are unknown here. The handshake still needs the token.
	name := hostname(u.Host)
	return name != "localhost" && p.hosts[name]
}

// forwardingHeaders are added by proxies and never by a browser or the CLI. The
// X-Forwarded-* family is matched by prefix. Keys are in canonical form.
var forwardingHeaders = map[string]bool{
	"Forwarded":           true,
	"Via":                 true,
	"X-Real-Ip":           true,
	"X-Client-Ip":         true,
	"X-Cluster-Client-Ip": true,
	"X-Original-Host":     true,
	"True-Client-Ip":      true,
	"Cf-Connecting-Ip":    true,
	"Cdn-Loop":            true,
}

// IsLocalRequest reports whether a request was made on this machine, directly:
// from a loopback peer, to localhost or a loopback address, and without any
// trace of a proxy. Only such requests are handed the API token. A proxy that
// rewrites Host and adds no header looks the same as a local client, so it has
// to authenticate its own visitors.
func IsLocalRequest(r *http.Request) bool {
	return isLoopbackPeer(r) && isLoopbackHost(r.Host) && !isForwarded(r.Header)
}

func isLoopbackHost(hostport string) bool {
	host := hostname(hostport)
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// isForwarded only looks at which headers are present: their values are
// whatever the sender chose.
func isForwarded(h http.Header) bool {
	for name := range h {
		name = http.CanonicalHeaderKey(name)
		if forwardingHeaders[name] || strings.HasPrefix(name, "X-Forwarded") {
			return true
		}
	}
	return false
}

// isLoopbackPeer checks the actual TCP peer address, never one from a header.
func isLoopbackPeer(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// hostname normalises "host", "host:port" and "[v6]:port" to a bare lower-case
// host without the trailing dot of a fully qualified name.
func hostname(hostport string) string {
	host := strings.TrimSpace(hostport)
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
	return strings.ToLower(strings.TrimSuffix(host, "."))
}
