// Package access decides which HTTP requests the management API and web UI
// answer: the Host they were addressed to, the Origin of WebSocket handshakes,
// and whether the peer is on this machine.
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
	name := hostname(u.Host)
	return name != "localhost" && p.hosts[name]
}

// IsLoopbackPeer checks the actual TCP peer address, deliberately ignoring
// proxy headers, which a client can set freely.
func IsLoopbackPeer(r *http.Request) bool {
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
