package utils

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const defaultCSVMaxBodyBytes int64 = 100 << 20 // 100 MiB

// AWS IMDSv2 IPv6 endpoint (ULA). Not classified as link-local by Go.
var awsMetadataIPv6 = net.ParseIP("fd00:ec2::254")

// ReadCSVBodyFromUrl downloads a CSV to a temp file and returns a ReadCloser
// that deletes the file on Close. The request is bound to ctx so cancel/deadline
// stops the fetch (dial and body copy honor the same context).
//
// Controls: ROS_CSV_ALLOWED_HOSTS (required; host or host:port), HTTPS by
// default (ROS_CSV_ALLOW_HTTP=true for plaintext), no proxies, no redirects,
// no userinfo, body size cap, dial-time block of link-local/metadata addresses.
func ReadCSVBodyFromUrl(ctx context.Context, rawURL string) (io.ReadCloser, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	u, err := validateCSVDownloadURL(rawURL)
	if err != nil {
		return nil, err
	}

	client := &http.Client{
		Timeout: csvDownloadTimeout(),
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return errors.New("CSV download redirects are disabled")
		},
		Transport: &http.Transport{
			// Intentionally nil: env proxies would dial the proxy and skip
			// destination IP checks (SSRF bypass).
			Proxy:               nil,
			DialContext:         safeCSVDialContext,
			ForceAttemptHTTP2:   true,
			MaxIdleConns:        4,
			IdleConnTimeout:     30 * time.Second,
			TLSHandshakeTimeout: 10 * time.Second,
		},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("build CSV request: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch CSV: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("unexpected status code %d fetching CSV from host %q", resp.StatusCode, u.Hostname())
	}

	tmp, err := os.CreateTemp("", "ros-csv-*.csv")
	if err != nil {
		return nil, fmt.Errorf("create temp file for CSV download: %w", err)
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()

	limited := http.MaxBytesReader(nil, resp.Body, csvMaxBodyBytes())
	if _, err := io.Copy(tmp, limited); err != nil {
		return nil, fmt.Errorf("download CSV to temp file: %w", err)
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("seek CSV temp file: %w", err)
	}
	cleanup = false
	return &tempFileReadCloser{File: tmp}, nil
}

func validateCSVDownloadURL(rawURL string) (*url.URL, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("parse CSV URL: %w", err)
	}
	switch u.Scheme {
	case "https":
		// ok
	case "http":
		if !csvAllowHTTP() {
			return nil, fmt.Errorf("CSV URL scheme must be https (set ROS_CSV_ALLOW_HTTP=true for trusted plaintext endpoints)")
		}
	default:
		return nil, fmt.Errorf("CSV URL scheme must be http or https")
	}
	if u.User != nil {
		return nil, fmt.Errorf("CSV URL must not include userinfo")
	}
	host := u.Hostname()
	if host == "" {
		return nil, fmt.Errorf("CSV URL must include a host")
	}
	port := u.Port()
	if port == "" {
		if u.Scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}

	allowed := strings.TrimSpace(os.Getenv("ROS_CSV_ALLOWED_HOSTS"))
	if allowed == "" {
		return nil, fmt.Errorf("CSV URL fetch blocked: ROS_CSV_ALLOWED_HOSTS is not configured")
	}
	if !hostPortAllowed(host, port, allowed) {
		return nil, fmt.Errorf("CSV URL host %q port %q is not allowed by ROS_CSV_ALLOWED_HOSTS", host, port)
	}
	return u, nil
}

// hostPortAllowed matches allowlist entries of the form "host" or "host:port".
// A bare host permits only ports 80 and 443. host:port requires an exact port match.
func hostPortAllowed(host, port, allowedList string) bool {
	for _, entry := range strings.Split(allowedList, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if eh, ep, err := net.SplitHostPort(entry); err == nil {
			if strings.EqualFold(eh, host) && ep == port {
				return true
			}
			continue
		}
		if strings.EqualFold(entry, host) && (port == "80" || port == "443") {
			return true
		}
	}
	return false
}

func csvAllowHTTP() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("ROS_CSV_ALLOW_HTTP"))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// SafeCSVURLForLog returns host/basename only — no query string or userinfo.
func SafeCSVURLForLog(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		base := filepath.Base(rawURL)
		if base == "." || base == "/" || base == "" {
			return "<invalid-csv-url>"
		}
		return base
	}
	base := filepath.Base(u.Path)
	if base == "." || base == "/" || base == "" {
		return u.Hostname()
	}
	return u.Hostname() + "/" + base
}

// safeCSVDialContext resolves addr and connects only to non-blocked IPs so an
// allowlisted hostname cannot rebind to metadata (e.g. 169.254.169.254).
func safeCSVDialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}

	var ips []net.IP
	if ip := net.ParseIP(host); ip != nil {
		ips = []net.IP{ip}
	} else {
		addrs, lookupErr := net.DefaultResolver.LookupIPAddr(ctx, host)
		if lookupErr != nil {
			return nil, fmt.Errorf("CSV dial DNS lookup for %q: %w", host, lookupErr)
		}
		for _, a := range addrs {
			ips = append(ips, a.IP)
		}
	}
	if len(ips) == 0 {
		return nil, fmt.Errorf("CSV dial: no addresses for %q", host)
	}

	var d net.Dialer
	var firstErr error
	for _, ip := range ips {
		if isBlockedDialIP(ip) {
			if firstErr == nil {
				firstErr = fmt.Errorf("CSV dial blocked to restricted address %s", ip)
			}
			continue
		}
		conn, dialErr := d.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if dialErr == nil {
			return conn, nil
		}
		if firstErr == nil {
			firstErr = dialErr
		}
	}
	if firstErr == nil {
		firstErr = fmt.Errorf("CSV dial: no safe addresses for %q", host)
	}
	return nil, firstErr
}

func isBlockedDialIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	// Cloud metadata / link-local SSRF targets. Loopback and RFC1918 stay
	// reachable when the hostname/IP is explicitly allowlisted (lab MinIO, httptest).
	if ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return true
	}
	if awsMetadataIPv6 != nil && ip.Equal(awsMetadataIPv6) {
		return true
	}
	return false
}

func csvMaxBodyBytes() int64 {
	raw := os.Getenv("ROS_CSV_MAX_BODY_BYTES")
	if raw == "" {
		return defaultCSVMaxBodyBytes
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n <= 0 {
		return defaultCSVMaxBodyBytes
	}
	return n
}

func csvDownloadTimeout() time.Duration {
	raw := os.Getenv("ROS_CSV_DOWNLOAD_TIMEOUT_SECS")
	if raw == "" {
		return 120 * time.Second
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return 120 * time.Second
	}
	return time.Duration(n) * time.Second
}

type tempFileReadCloser struct {
	*os.File
}

func (t *tempFileReadCloser) Close() error {
	name := t.Name()
	return errors.Join(t.File.Close(), os.Remove(name))
}
