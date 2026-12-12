// Package simpleproxy supports plain authenticated HTTP and SOCKS5 proxy entries.
package simpleproxy

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

// Proxy is a plain authenticated HTTP or SOCKS5 proxy endpoint.
type Proxy struct {
	// Scheme is "http" or "socks5"; empty means "http".
	Scheme   string
	Host     string
	Port     int
	Username string
	Password string
}

// Parse parses [scheme://]host:port:username:password proxy entries. The
// scheme is http (the default) or socks5; the host is an IPv4 address or a
// dotted DNS name.
func Parse(line string) (Proxy, error) {
	line = strings.TrimSpace(line)
	scheme := "http"
	if before, after, ok := strings.Cut(line, "://"); ok {
		scheme = strings.ToLower(before)
		line = after
	}
	if scheme != "http" && scheme != "socks5" {
		return Proxy{}, errors.New("proxy scheme must be http or socks5")
	}

	parts := strings.Split(line, ":")
	if len(parts) != 4 {
		return Proxy{}, errors.New("proxy line must use host:port:username:password format")
	}

	host := strings.TrimSpace(parts[0])
	if !validHost(host) {
		return Proxy{}, errors.New("proxy host must be an IPv4 address or a DNS name")
	}

	port, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil || port <= 0 {
		return Proxy{}, errors.New("proxy port must be positive")
	}

	proxy := Proxy{
		Scheme:   scheme,
		Host:     host,
		Port:     port,
		Username: strings.TrimSpace(parts[2]),
		Password: strings.TrimSpace(parts[3]),
	}
	if proxy.Username == "" {
		return Proxy{}, errors.New("proxy username is required")
	}
	if proxy.Password == "" {
		return Proxy{}, errors.New("proxy password is required")
	}

	return proxy, nil
}

// validHost accepts an IPv4 address or a DNS name with at least two labels,
// so a typo such as "not-an-ip" or "40.27.182" is still rejected.
func validHost(host string) bool {
	if ip := net.ParseIP(host); ip != nil {
		return ip.To4() != nil
	}
	labels := strings.Split(host, ".")
	if len(labels) < 2 {
		return false
	}
	numeric := true
	for _, label := range labels {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, r := range label {
			switch {
			case r >= '0' && r <= '9':
			case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r == '-':
				numeric = false
			default:
				return false
			}
		}
	}
	return !numeric
}

// ParseLines parses newline-separated proxy entries, ignoring blank lines.
func ParseLines(lines string) ([]Proxy, error) {
	var proxies []Proxy
	for _, line := range strings.Split(lines, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}

		proxy, err := Parse(line)
		if err != nil {
			return nil, err
		}
		proxies = append(proxies, proxy)
	}

	return proxies, nil
}

// URL returns an authenticated proxy URL.
func (p Proxy) URL() *url.URL {
	scheme := p.Scheme
	if scheme == "" {
		scheme = "http"
	}
	return &url.URL{
		Scheme: scheme,
		Host:   fmt.Sprintf("%s:%d", p.Host, p.Port),
		User:   url.UserPassword(p.Username, p.Password),
	}
}

// IPv4Range expands a proxy by replacing its final IPv4 octet with each value
// in the inclusive range [start, end].
func IPv4Range(proxy Proxy, start, end int) ([]Proxy, error) {
	if start < 1 || end > 255 {
		return nil, errors.New("last octet range must be between 1 and 255")
	}
	if end < start {
		return nil, errors.New("last octet range end must be greater than or equal to start")
	}

	ip := net.ParseIP(proxy.Host).To4()
	if ip == nil {
		return nil, errors.New("proxy host must be an IPv4 address")
	}

	proxies := make([]Proxy, 0, end-start+1)
	for last := start; last <= end; last++ {
		next := proxy
		next.Host = fmt.Sprintf("%d.%d.%d.%d", ip[0], ip[1], ip[2], last)
		proxies = append(proxies, next)
	}

	return proxies, nil
}
