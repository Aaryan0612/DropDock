package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	DefaultListenAddr            = "127.0.0.1:8787"
	DefaultMaxFileSizeBytes      = int64(100) << 30 // 100 GiB
	DefaultMaxFilesPerFolder     = 1000
	DefaultMaxConcurrentUploads  = 2
	DefaultMinDiskReserveBytes   = int64(20) << 30 // 20 GiB
	DefaultMinDiskReservePercent = 5
)

// Config defines the validated runtime configuration for DropDock.
type Config struct {
	ListenAddr            string
	StateDir              string
	DevHTTP               bool
	AllowedOrigins        []string
	MaxFileSizeBytes      int64
	MaxFilesPerFolder     int
	MaxConcurrentUploads  int
	MinDiskReserveBytes   int64
	MinDiskReservePercent int
}

// Default returns conservative, loopback-only defaults.
func Default(stateDir string) Config {
	return Config{
		ListenAddr:            DefaultListenAddr,
		StateDir:              stateDir,
		DevHTTP:               false,
		MaxFileSizeBytes:      DefaultMaxFileSizeBytes,
		MaxFilesPerFolder:     DefaultMaxFilesPerFolder,
		MaxConcurrentUploads:  DefaultMaxConcurrentUploads,
		MinDiskReserveBytes:   DefaultMinDiskReserveBytes,
		MinDiskReservePercent: DefaultMinDiskReservePercent,
	}
}

// Validate enforces loopback-only binding and safe operational bounds.
func (c Config) Validate() error {
	if strings.TrimSpace(c.StateDir) == "" {
		return errors.New("state_dir must not be empty")
	}
	if !filepath.IsAbs(c.StateDir) {
		return errors.New("state_dir must be an absolute path")
	}

	host, port, err := net.SplitHostPort(c.ListenAddr)
	if err != nil {
		return fmt.Errorf("invalid listen_addr %q: %w", c.ListenAddr, err)
	}
	if port == "" {
		return errors.New("listen_addr must include a port")
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return fmt.Errorf("listen_addr host %q must be a loopback IP (for example 127.0.0.1)", host)
	}

	if c.MaxFileSizeBytes <= 0 {
		return errors.New("max_file_size_bytes must be positive")
	}
	if c.MaxFilesPerFolder <= 0 {
		return errors.New("max_files_per_folder must be positive")
	}
	if c.MaxConcurrentUploads <= 0 {
		return errors.New("max_concurrent_uploads must be positive")
	}
	if c.MinDiskReserveBytes < 0 {
		return errors.New("min_disk_reserve_bytes must be non-negative")
	}
	if c.MinDiskReservePercent < 0 || c.MinDiskReservePercent > 95 {
		return errors.New("min_disk_reserve_percent must be between 0 and 95")
	}

	for _, origin := range c.AllowedOrigins {
		if _, err := ParseCanonicalOrigin(origin, c.DevHTTP); err != nil {
			return fmt.Errorf("allowed_origin %w", err)
		}
	}
	return nil
}

// ParseCanonicalOrigin validates that raw is a canonical scheme://host[:port] origin
// with no userinfo, opaque form, path, trailing slash, query, or fragment,
// a non-empty hostname, valid explicit port (1-65535), and valid bracketed IPv6 if used.
func ParseCanonicalOrigin(raw string, allowHTTP bool) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("%q: %w", raw, err)
	}
	if u.Opaque != "" || u.User != nil || u.Host == "" || u.Path != "" || u.RawPath != "" || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("%q must be a canonical origin (scheme://host[:port])", raw)
	}
	if allowHTTP {
		if u.Scheme != "http" && u.Scheme != "https" {
			return "", fmt.Errorf("%q must use http or https in dev mode", raw)
		}
	} else if u.Scheme != "https" {
		return "", fmt.Errorf("%q must use https in production", raw)
	}
	if err := validateAuthority(u.Host); err != nil {
		return "", fmt.Errorf("%q: %w", raw, err)
	}
	return strings.ToLower(u.Scheme + "://" + u.Host), nil
}

func validateAuthority(hostport string) error {
	// Bracketed IPv6 without port: e.g. [::1]
	if strings.HasPrefix(hostport, "[") && strings.HasSuffix(hostport, "]") {
		ipStr := strings.TrimSuffix(strings.TrimPrefix(hostport, "["), "]")
		if net.ParseIP(ipStr) == nil {
			return fmt.Errorf("invalid IPv6 host %q", hostport)
		}
		return nil
	}
	if strings.Contains(hostport, ":") {
		host, portStr, err := net.SplitHostPort(hostport)
		if err != nil {
			return fmt.Errorf("invalid host:port %q: %w", hostport, err)
		}
		if host == "" {
			return fmt.Errorf("empty host in %q", hostport)
		}
		if portStr == "" {
			return fmt.Errorf("empty port in %q", hostport)
		}
		port, err := strconv.Atoi(portStr)
		if err != nil || port < 1 || port > 65535 {
			return fmt.Errorf("port %q out of range [1,65535]", portStr)
		}
		if strings.HasPrefix(hostport, "[") && net.ParseIP(host) == nil {
			return fmt.Errorf("invalid IPv6 host %q", host)
		}
		return nil
	}
	if hostport == "" {
		return errors.New("empty host")
	}
	return nil
}
