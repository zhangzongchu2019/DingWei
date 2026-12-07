package mcpgw

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	ID         string   `json:"client_id"`
	Name       string   `json:"client_name"`
	Redirects  []string `json:"redirect_uris"`
	AuthMethod string   `json:"token_endpoint_auth_method"`
	Grants     []string `json:"grant_types"`
	Responses  []string `json:"response_types"`
}
type ClientResolver interface {
	Resolve(context.Context, string) (Client, error)
}

// MetadataClients 通过 HTTPS 获取 CIMD；禁止代理、跨站重定向和私网/DNS 回绑。
// 不读取环境代理或平台凭据，不给请求带任何认证。
type MetadataClients struct{}

func publicIP(ip net.IP) bool {
	return ip != nil && ip.IsGlobalUnicast() && !ip.IsPrivate() && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() && !ip.IsUnspecified() && !ip.IsMulticast() && !specialIP(ip)
}

var specialNetworks = func() []*net.IPNet {
	var out []*net.IPNet
	for _, network := range []struct { address net.IP; prefix, width int }{
		{net.IPv4(0, 0, 0, 0), 8, 32}, {net.IPv4(100, 64, 0, 0), 10, 32},
		{net.IPv4(192, 0, 0, 0), 24, 32}, {net.IPv4(192, 0, 2, 0), 24, 32},
		{net.IPv4(192, 88, 99, 0), 24, 32}, {net.IPv4(198, 18, 0, 0), 15, 32},
		{net.IPv4(198, 51, 100, 0), 24, 32}, {net.IPv4(203, 0, 113, 0), 24, 32},
		{net.IPv4(240, 0, 0, 0), 4, 32},
		{net.IP{0x20, 0x01, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, 32, 128},
		{net.IP{0x20, 0x01, 0x0d, 0xb8, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, 32, 128},
		{net.IP{0x20, 0x02, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, 16, 128},
	} {
		out = append(out, &net.IPNet{IP: network.address, Mask: net.CIDRMask(network.prefix, network.width)})
	}
	return out
}()

func specialIP(ip net.IP) bool {
	for _, n := range specialNetworks {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

func metadataURL(id string) bool {
	u, e := url.Parse(id)
	return e == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.Path != "" && u.Path != "/" && u.Fragment == "" && u.Opaque == "" && (u.Port() == "" || u.Port() == "443")
}
func (MetadataClients) Resolve(ctx context.Context, id string) (Client, error) {
	if !metadataURL(id) {
		return Client{}, errParams
	}
	dial := func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, e := net.SplitHostPort(address)
		if e != nil {
			return nil, e
		}
		ips, e := net.DefaultResolver.LookupIPAddr(ctx, host)
		if e != nil || len(ips) == 0 {
			return nil, errors.New("CIMD DNS rejected")
		}
		for _, ip := range ips {
			if !publicIP(ip.IP) {
				return nil, errors.New("CIMD address rejected")
			}
		}
		d := net.Dialer{Timeout: 5 * time.Second}
		return d.DialContext(ctx, network, net.JoinHostPort(ips[0].IP.String(), port))
	}
	tr := &http.Transport{DialContext: dial, TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}, TLSHandshakeTimeout: 5 * time.Second, ResponseHeaderTimeout: 5 * time.Second, MaxResponseHeaderBytes: 16384}
	defer tr.CloseIdleConnections()
	c := &http.Client{Transport: tr, Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return errors.New("CIMD redirect rejected") }}
	return fetchClient(ctx, id, c)
}
func fetchClient(ctx context.Context, id string, c *http.Client) (Client, error) {
	req, e := http.NewRequestWithContext(ctx, "GET", id, nil)
	if e != nil {
		return Client{}, errParams
	}
	req.Header.Set("Accept", "application/json")
	resp, e := c.Do(req)
	if e != nil {
		return Client{}, errParams
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return Client{}, errParams
	}
	b, e := io.ReadAll(io.LimitReader(resp.Body, 65537))
	if e != nil || len(b) > 65536 {
		return Client{}, errParams
	}
	var client Client
	if json.Unmarshal(b, &client) != nil || validateClient(client, id) != nil {
		return Client{}, errParams
	}
	return client, nil
}
func validRedirect(raw string) bool {
	u, e := url.Parse(raw)
	if e != nil || u.Host == "" || u.User != nil || u.Fragment != "" || u.Opaque != "" {
		return false
	}
	// RFC 8252 §7.3 permits native apps to receive authorization responses on
	// a loopback listener, including the reserved localhost hostname. HTTPS
	// matching remains unchanged; localhost is accepted only for HTTP callbacks.
	host := u.Hostname()
	ip := net.ParseIP(host)
	httpLoopback := ip != nil && ip.IsLoopback() || strings.EqualFold(host, "localhost")
	return u.Scheme == "https" && !strings.EqualFold(host, "localhost") || u.Scheme == "http" && httpLoopback
}
func validateClient(c Client, id string) error {
	if c.ID != id || !metadataURL(id) || strings.TrimSpace(c.Name) == "" || len(c.Redirects) == 0 || (c.AuthMethod != "" && c.AuthMethod != "none") {
		return errParams
	}
	for _, r := range c.Redirects {
		if !validRedirect(r) {
			return errParams
		}
	}
	hasAuthorizationCode := false
	for _, v := range c.Grants {
		switch v {
		case "authorization_code":
			hasAuthorizationCode = true
		case "refresh_token":
			// CIMD may advertise refresh support; this gateway still only issues
			// authorization-code grants at the token endpoint.
		default:
			return errParams
		}
	}
	if !hasAuthorizationCode {
		return errParams
	}
	for _, v := range c.Responses {
		if v != "code" {
			return errParams
		}
	}
	return nil
}
func registered(c Client, redirect string) bool {
	if !validRedirect(redirect) {
		return false
	}
	requested, _ := url.Parse(redirect)
	for _, raw := range c.Redirects {
		if raw == redirect {
			return true
		}
		allowed, err := url.Parse(raw)
		if err != nil || !validRedirect(raw) {
			continue
		}
		host := allowed.Hostname()
		requestedHost := requested.Hostname()
		isIPLoopback := host == "127.0.0.1" || host == "::1"
		isLocalhost := strings.EqualFold(host, "localhost")
		hostMatches := requestedHost == host
		if isLocalhost {
			hostMatches = strings.EqualFold(requestedHost, host)
		}
		if (!isIPLoopback && !isLocalhost) || !hostMatches {
			continue
		}
		// RFC 8252 7.3: ignore the registered port for the same loopback IP or
		// exact localhost hostname; scheme, escaped path and query stay exact.
		// Preserve query/escaped path and all other URI components exactly.
		if allowed.Scheme != requested.Scheme || strings.SplitN(raw, ":", 2)[0] != strings.SplitN(redirect, ":", 2)[0] || allowed.EscapedPath() != requested.EscapedPath() || allowed.RawQuery != requested.RawQuery || allowed.ForceQuery != requested.ForceQuery {
			continue
		}
		if port := requested.Port(); port != "" {
			n, err := strconv.Atoi(port)
			if err != nil || n < 1 || n > 65535 {
				continue
			}
		}
		return true
	}
	return false
}
