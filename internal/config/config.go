package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"path/filepath"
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
		u, err := url.Parse(origin)
		if err != nil || u.Host == "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
			return fmt.Errorf("allowed_origin %q must be a canonical origin without path/query/fragment", origin)
		}
		if c.DevHTTP {
			if u.Scheme != "http" && u.Scheme != "https" {
				return fmt.Errorf("allowed_origin %q must use http or https in dev mode", origin)
			}
		} else if u.Scheme != "https" {
			return fmt.Errorf("allowed_origin %q must use https in production", origin)
		}
	}
	return nil
}
