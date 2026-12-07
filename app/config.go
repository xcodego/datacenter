package app

import "fmt"

// DataSource holds connection settings for one configured engine.
type DataSource struct {
	Name     string      `yaml:"name"`
	Type     string      `yaml:"type"`
	Host     string      `yaml:"host"`
	Port     int         `yaml:"port"`
	User     string      `yaml:"user"`
	Password string      `yaml:"password"`
	Database string      `yaml:"database"`
	Region   string      `yaml:"region"`
	TLS      TLSSettings `yaml:"tls"`
}

// Config is the root config.yaml structure.
type Config struct {
	Port    int          `yaml:"port"`
	Engines []DataSource `yaml:"engines"`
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
	if d.Database != "" {
		info["database"] = d.Database
	}
	if d.Region != "" {
		info["region"] = d.Region
	}
	if d.TLS.Enabled {
		info["tls"] = true
		if d.TLS.InsecureSkipVerify {
			info["tls_insecure_skip_verify"] = true
		}
	}
	return info
}
