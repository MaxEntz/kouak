package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// DefaultPort is used when the server address has no port.
const DefaultPort = "7676"

// Config is stored in $XDG_CONFIG_HOME/kouak/config.json (default ~/.config).
type Config struct {
	Server   string `json:"server"`
	Token    string `json:"token,omitempty"`
	Username string `json:"username,omitempty"`
}

// ConfigDir returns the kouak config directory.
func ConfigDir() (string, error) {
	if d := os.Getenv("XDG_CONFIG_HOME"); d != "" {
		return filepath.Join(d, "kouak"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "kouak"), nil
}

// CacheDir returns the kouak cache directory (used by `kouak prompt`).
func CacheDir() (string, error) {
	if d := os.Getenv("XDG_CACHE_HOME"); d != "" {
		return filepath.Join(d, "kouak"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".cache", "kouak"), nil
}

func configPath() (string, error) {
	d, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "config.json"), nil
}

// LoadConfig reads the config. KOUAK_SERVER overrides the server address.
func LoadConfig() (*Config, error) {
	c := &Config{Server: "http://127.0.0.1:" + DefaultPort}
	p, err := configPath()
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(p)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err == nil {
		if err := json.Unmarshal(b, c); err != nil {
			return nil, fmt.Errorf("config %s illisible: %w", p, err)
		}
	}
	if env := os.Getenv("KOUAK_SERVER"); env != "" {
		if c.Server, err = NormalizeServer(env); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// Save writes the config with 0600 permissions (it contains the token).
func (c *Config) Save() error {
	p, err := configPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(c, "", "  ")
	return os.WriteFile(p, b, 0o600)
}

// NormalizeServer turns what a user types into a base URL. A bare IP is
// enough: "203.0.113.7" becomes "http://203.0.113.7:7676".
func NormalizeServer(in string) (string, error) {
	in = strings.TrimSpace(in)
	if in == "" {
		return "", errors.New("adresse de serveur vide")
	}
	if !strings.Contains(in, "://") {
		in = strings.TrimRight(in, "/")
		host, port := in, DefaultPort
		if ip := net.ParseIP(in); ip == nil || ip.To4() != nil {
			// Not a bare IPv6: may carry a port ("1.2.3.4:8080", "[::1]:8080").
			if h, p, err := net.SplitHostPort(in); err == nil {
				host, port = h, p
			}
		}
		in = "http://" + net.JoinHostPort(strings.Trim(host, "[]"), port)
	}
	u, err := url.Parse(in)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", fmt.Errorf("adresse de serveur invalide: %q", in)
	}
	return u.Scheme + "://" + u.Host, nil
}
