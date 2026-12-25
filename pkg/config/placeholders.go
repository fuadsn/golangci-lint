package config

import (
	"path/filepath"
	"strings"
)

const (
	// placeholderBasePath used inside linters to evaluate relative paths.
	placeholderBasePath = "${base-path}"

	// placeholderConfigPath used inside linters to paths relative to configuration.
	placeholderConfigPath = "${config-path}"
)

// NewPlaceholderReplacer uses slash-separated paths so Windows separators don't become glob escapes.
func NewPlaceholderReplacer(cfg *Config) *strings.Replacer {
	return strings.NewReplacer(
		placeholderBasePath, filepath.ToSlash(cfg.GetBasePath()),
		placeholderConfigPath, filepath.ToSlash(cfg.GetConfigDir()),
	)
}
