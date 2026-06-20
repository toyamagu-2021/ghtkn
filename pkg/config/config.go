// Package config provides helpers for resolving ghtkn's configuration file path.
package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/suzuki-shunsuke/ghtkn-go-sdk/ghtkn"
	"gopkg.in/yaml.v3"
)

// ResolvePath returns the configuration file path to use.
// When p is non-empty (i.e. the -c flag was given), it is returned unchanged.
// Otherwise the default path is resolved via the ghtkn SDK, which consults
// GHTKN_CONFIG, then XDG_CONFIG_HOME, then HOME.
func ResolvePath(p string) (string, error) {
	if p != "" {
		return p, nil
	}
	p, err := ghtkn.GetConfigPath()
	if err != nil {
		return "", fmt.Errorf("get the config path: %w", err)
	}
	return p, nil
}

// SkipAccountPicker reports whether the device-flow URL should bypass GitHub's
// account picker. GHTKN_SKIP_ACCOUNT_PICKER takes precedence over the setting
// in the configuration file.
func SkipAccountPicker(path string) (bool, error) {
	if value, ok := os.LookupEnv("GHTKN_SKIP_ACCOUNT_PICKER"); ok {
		enabled, err := strconv.ParseBool(value)
		if err != nil {
			return false, fmt.Errorf("parse GHTKN_SKIP_ACCOUNT_PICKER: %w", err)
		}
		return enabled, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false, fmt.Errorf("read the configuration file: %w", err)
	}
	var cfg struct {
		SkipAccountPicker bool `yaml:"skip_account_picker"`
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return false, fmt.Errorf("parse the configuration file: %w", err)
	}
	return cfg.SkipAccountPicker, nil
}
