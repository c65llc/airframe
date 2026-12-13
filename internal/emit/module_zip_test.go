// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"archive/zip"
	"context"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFigmaGoldenPathsCanBeDownloadedAsAGoModule(t *testing.T) {
	const modulePath = "example.invalid/airframe-fixtures"
	const version = "v0.0.0"
	temporary := t.TempDir()
	proxyDirectory := filepath.Join(temporary, "proxy")
	versionDirectory := filepath.Join(proxyDirectory, modulePath, "@v")
	require.NoError(t, os.MkdirAll(versionDirectory, 0o755))
	moduleText := []byte("module " + modulePath + "\n")
	require.NoError(t, os.WriteFile(filepath.Join(versionDirectory, version+".mod"), moduleText, 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(versionDirectory, "list"), []byte(version+"\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(versionDirectory, version+".info"), []byte(`{"Version":"v0.0.0","Time":"2026-01-01T00:00:00Z"}`), 0o644))
	archive, err := os.Create(filepath.Join(versionDirectory, version+".zip"))
	require.NoError(t, err)
	writer := zip.NewWriter(archive)
	prefix := modulePath + "@" + version + "/"
	moduleFile, err := writer.Create(prefix + "go.mod")
	require.NoError(t, err)
	_, err = moduleFile.Write(moduleText)
	require.NoError(t, err)
	require.NoError(t, filepath.WalkDir(figmaGoldenDir, func(path string, entry fs.DirEntry, walkError error) error {
		if walkError != nil || entry.IsDir() {
			return walkError
		}
		relative, relativeError := filepath.Rel(figmaGoldenDir, path)
		if relativeError != nil {
			return relativeError
		}
		_, createError := writer.Create(prefix + "fixtures/" + filepath.ToSlash(relative))
		return createError
	}))
	require.NoError(t, writer.Close())
	require.NoError(t, archive.Close())
	proxyPath := filepath.ToSlash(proxyDirectory)
	if !strings.HasPrefix(proxyPath, "/") {
		proxyPath = "/" + proxyPath
	}
	proxyURL := (&url.URL{Scheme: "file", Path: proxyPath}).String()
	settings := map[string]string{
		"GOPROXY": proxyURL, "GONOPROXY": "", "GOPRIVATE": "",
		"GONOSUMDB": modulePath, "GOMODCACHE": filepath.Join(temporary, "cache"),
		"GOWORK": "off", "GOTOOLCHAIN": "local", "GOFLAGS": "-modcacherw",
	}
	testContext, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	command := exec.CommandContext(testContext, "go", "mod", "download", "-json", modulePath+"@"+version)
	command.Dir = temporary
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if _, overridden := settings[key]; !overridden {
			command.Env = append(command.Env, entry)
		}
	}
	for key, value := range settings {
		command.Env = append(command.Env, key+"="+value)
	}
	output, err := command.CombinedOutput()
	require.NoError(t, err, "Committed fixtures must pass Go's real module ZIP validation: %s", output)
}
