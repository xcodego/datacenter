package app

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// DataSource holds connection settings for one configured engine.
type DataSource struct {
	Name          string      `yaml:"name"`
	Type          string      `yaml:"type"`
	Host          string      `yaml:"host"` // host, host:port, or comma-separated host:port list
	Port          int         `yaml:"port"` // optional; used only when Host has no port
	HostFrom      string      `yaml:"host_from"`
	HostTo        string      `yaml:"host_to"`
	User          string      `yaml:"user"`
	Password      string      `yaml:"password"`
	SASLMechanism string      `yaml:"sasl_mechanism"`
	Database      string      `yaml:"database"`
	Region        string      `yaml:"region"`
	TLS           TLSSettings `yaml:"tls"`
}

// Addr returns the first host:port. Host may already include a port
// (e.g. "192.168.0.30:4000"); otherwise Port is appended when set.
func (d DataSource) Addr() string {
	addrs := d.Addrs()
	if len(addrs) == 0 {
		return ""
	}
	return addrs[0]
}

// HostPort splits the first endpoint into host and port.
// If the host has no port, Port is used; defaultPort is the final fallback.
func (d DataSource) HostPort(defaultPort int) (host string, port int, err error) {
	addr := d.Addr()
	if addr == "" {
		return "", 0, fmt.Errorf("empty host")
	}
	if i := strings.LastIndex(addr, ":"); i > 0 {
		host = addr[:i]
		p, perr := strconv.Atoi(addr[i+1:])
		if perr != nil || p <= 0 {
			return "", 0, fmt.Errorf("invalid host:port %q", addr)
		}
		return host, p, nil
	}
	if d.Port > 0 {
		return addr, d.Port, nil
	}
	if defaultPort > 0 {
		return addr, defaultPort, nil
	}
	return "", 0, fmt.Errorf("port required for %q", addr)
}

// Addrs returns all host:port endpoints. Host may be comma-separated
// (e.g. "a:7001,b:7002"). Segments without a port use Port when set.
func (d DataSource) Addrs() []string {
	parts := strings.Split(d.Host, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if d.Port > 0 && !strings.Contains(p, ":") {
			p = fmt.Sprintf("%s:%d", p, d.Port)
		}
		out = append(out, p)
	}
	return out
}

// Config is the root config.yaml structure.
type Config struct {
	Title             string       `yaml:"title"`
	Port              int          `yaml:"port"`
	Meta              string       `yaml:"meta"`
	LuaStopTimeoutSec int          `yaml:"lua_stop_timeout_sec"`
	Engines           []DataSource `yaml:"engines"`
}

// LuaStopTimeout returns the graceful stop timeout for Lua long-running tasks.
// Defaults to 10 seconds when unset or <= 0.
func (c *Config) LuaStopTimeout() time.Duration {
	if c == nil || c.LuaStopTimeoutSec <= 0 {
		return 10 * time.Second
	}
	return time.Duration(c.LuaStopTimeoutSec) * time.Second
}

// EngineEntry is a named datasource from config.
type EngineEntry struct {
	Name string
	DS   DataSource
}

// EngineList returns only configured engines (must have name + type).
func (c *Config) EngineList() []EngineEntry {
	out := make([]EngineEntry, 0, len(c.Engines))
	seen := map[string]struct{}{}
	for _, ds := range c.Engines {
		name := ds.Name
		if name == "" || ds.Type == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		out = append(out, EngineEntry{Name: name, DS: ds})
	}
	return out
}

// ValidateEngines checks required fields.
func (c *Config) ValidateEngines() error {
	for i, ds := range c.Engines {
		if ds.Name == "" {
			return fmt.Errorf("engines[%d]: name required", i)
		}
		if ds.Type == "" {
			return fmt.Errorf("engine %q: type required", ds.Name)
		}
	}
	return nil
}

// MaskedInfo returns non-secret connection info for the UI.
func (d DataSource) MaskedInfo() map[string]any {
	info := map[string]any{
		"name": d.Name,
		"type": d.Type,
		"host": d.Host,
		"user": d.User,
	}
	if d.Port > 0 {
		info["port"] = d.Port
	}
	if d.HostFrom != "" {
		info["host_from"] = d.HostFrom
	}
	if d.HostTo != "" {
		info["host_to"] = d.HostTo
	}
	if d.Database != "" {
		info["database"] = d.Database
	}
	if d.Region != "" {
		info["region"] = d.Region
	}
	if d.SASLMechanism != "" {
		info["sasl_mechanism"] = d.SASLMechanism
	}
	if d.TLS.Enabled {
		info["tls"] = true
		if d.TLS.InsecureSkipVerify {
			info["tls_insecure_skip_verify"] = true
		}
	}
	return info
}
