package config

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewPlaceholderReplacer(t *testing.T) {
	cfg := &Config{basePath: "/src/repo", cfgDir: "/src/config"}
	replacer := NewPlaceholderReplacer(cfg)

	assert.Equal(t, "/src/repo/pkg/a.go", replacer.Replace("${base-path}/pkg/a.go"))
	assert.Equal(t, `!/src/config/**/\[generated\].go`, replacer.Replace(`!${config-path}/**/\[generated\].go`))
}

func TestNewPlaceholderReplacerWindows(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("requires Windows path separators")
	}

	cfg := &Config{basePath: `D:\a\repo\repo\repro`, cfgDir: `\\server\share\config`}
	replacer := NewPlaceholderReplacer(cfg)

	assert.Equal(t, "D:/a/repo/repo/repro/pkg/a.go", replacer.Replace("${base-path}/pkg/a.go"))
	assert.Equal(t, `!//server/share/config/**/\[generated\].go`, replacer.Replace(`!${config-path}/**/\[generated\].go`))
}
