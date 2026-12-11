package php

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	dbq "github.com/danielgormly/devctl/db/queries"
	"github.com/danielgormly/devctl/paths"
)

// CLIChoice is the PHP CLI that runs for a directory. Site is the domain of
// the site that contains the directory, or "" outside every site.
type CLIChoice struct {
	Version string
	Site    string
}

// DefaultVersion is the PHP version used where no site sets one: the
// default_php_version setting when it is installed, else the newest installed
// version, else "". installed is newest first.
func DefaultVersion(setting string, installed []string) string {
	if setting != "" && slices.Contains(installed, setting) {
		return setting
	}
	if len(installed) > 0 {
		return installed[0]
	}
	return ""
}

// CLIFor picks the PHP CLI for dir. cliVersions are the installed versions
// that have a CLI binary, newest first.
func CLIFor(dir string, sites []dbq.Site, defaultSetting string, cliVersions []string) (CLIChoice, error) {
	site, _ := siteForDir(dir, sites)
	if site.PhpVersion != "" {
		if !slices.Contains(cliVersions, site.PhpVersion) {
			return CLIChoice{}, fmt.Errorf("PHP %s for %s is not installed. Install it in the devctl dashboard or change the site's PHP version.", site.PhpVersion, site.Domain)
		}
		return CLIChoice{Version: site.PhpVersion, Site: site.Domain}, nil
	}
	ver := DefaultVersion(defaultSetting, cliVersions)
	if ver == "" {
		return CLIChoice{}, errors.New("no PHP version with a CLI is installed. Install one in the devctl dashboard.")
	}
	return CLIChoice{Version: ver, Site: site.Domain}, nil
}

// CLIVersions returns the installed PHP versions that have a CLI binary,
// newest first.
func CLIVersions(serverRoot string) ([]string, error) {
	versions, err := InstalledVersions(serverRoot)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, v := range versions {
		if _, err := os.Stat(filepath.Join(PHPDir(v.Version, serverRoot), "php")); err == nil {
			out = append(out, v.Version)
		}
	}
	return out, nil
}

// CLIWrapperPath is the bin/php{ver} wrapper that runs one PHP version's CLI.
func CLIWrapperPath(serverRoot, ver string) string {
	return filepath.Join(paths.BinDir(serverRoot), "php"+ver)
}

// EnsureCLIShim writes bin/php while at least one PHP version has a CLI
// binary, and removes it otherwise. The shim calls the running devctl binary,
// which asks the daemon which PHP version runs in the cwd.
func EnsureCLIShim(serverRoot string) error {
	versions, err := CLIVersions(serverRoot)
	if err != nil {
		return fmt.Errorf("php shim: %w", err)
	}
	devctl, err := os.Executable()
	if err != nil {
		return fmt.Errorf("php shim: %w", err)
	}
	shim := filepath.Join(paths.BinDir(serverRoot), "php")
	if err := os.Remove(shim); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("php shim: %w", err)
	}
	if len(versions) == 0 {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(shim), 0755); err != nil {
		return fmt.Errorf("php shim: %w", err)
	}
	script := "#!/bin/sh\nexec " + strconv.Quote(devctl) + " php-shim \"$@\"\n"
	if err := os.WriteFile(shim, []byte(script), 0755); err != nil {
		return fmt.Errorf("write php shim: %w", err)
	}
	return nil
}

// siteForDir returns the site whose root_path contains dir. Nested roots
// resolve to the deepest one. Symlinks are resolved on both sides.
func siteForDir(dir string, sites []dbq.Site) (dbq.Site, bool) {
	dir = resolvePath(dir)
	var best dbq.Site
	bestLen := -1
	for _, s := range sites {
		if s.RootPath == "" {
			continue
		}
		root := resolvePath(s.RootPath)
		rel, err := filepath.Rel(root, dir)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		if len(root) > bestLen {
			best, bestLen = s, len(root)
		}
	}
	return best, bestLen >= 0
}

func resolvePath(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return filepath.Clean(p)
}
