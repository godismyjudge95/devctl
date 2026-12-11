package php

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	dbq "github.com/danielgormly/devctl/db/queries"
	"github.com/danielgormly/devctl/paths"
)

// bin/php calls the running binary with "php-shim". In tests that binary is
// the test binary, so it plays the devctl role and prints what it got.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "php-shim" {
		fmt.Println(strings.Join(os.Args[2:], " "))
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func mkdirs(t *testing.T, dirs ...string) {
	t.Helper()
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSiteForDir(t *testing.T) {
	base := t.TempDir()
	app := filepath.Join(base, "app")
	inner := filepath.Join(app, "packages", "inner")
	target := filepath.Join(base, "target")
	mkdirs(t, filepath.Join(app, "public"), filepath.Join(inner, "src"), filepath.Join(base, "apple"), filepath.Join(base, "other"), filepath.Join(target, "src"))
	if err := os.Symlink(app, filepath.Join(base, "app-link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(base, "target-link")); err != nil {
		t.Fatal(err)
	}
	sites := []dbq.Site{
		{Domain: "proxy.test", RootPath: ""},
		{Domain: "app.test", RootPath: app},
		{Domain: "inner.test", RootPath: inner},
		{Domain: "linked.test", RootPath: filepath.Join(base, "target-link")},
	}

	cases := []struct {
		name, dir, want string
	}{
		{"site root", app, "app.test"},
		{"subdirectory", filepath.Join(app, "public"), "app.test"},
		{"sibling that shares a name prefix", filepath.Join(base, "apple"), ""},
		{"nested site wins", filepath.Join(inner, "src"), "inner.test"},
		{"outside every site", filepath.Join(base, "other"), ""},
		{"cwd through a symlink", filepath.Join(base, "app-link", "public"), "app.test"},
		{"root registered through a symlink", filepath.Join(target, "src"), "linked.test"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			site, ok := siteForDir(c.dir, sites)
			got := ""
			if ok {
				got = site.Domain
			}
			if got != c.want {
				t.Fatalf("siteForDir(%s) = %q, want %q", c.dir, got, c.want)
			}
		})
	}
}

func TestCLIFor(t *testing.T) {
	base := t.TempDir()
	old := filepath.Join(base, "old")
	nocli := filepath.Join(base, "nocli")
	static := filepath.Join(base, "static")
	outside := filepath.Join(base, "outside")
	mkdirs(t, filepath.Join(old, "public"), nocli, static, outside)
	sites := []dbq.Site{
		{Domain: "old.test", RootPath: old, PhpVersion: "8.2"},
		{Domain: "nocli.test", RootPath: nocli, PhpVersion: "8.4"},
		{Domain: "static.test", RootPath: static},
	}
	cli := []string{"8.3", "8.2"}

	cases := []struct {
		name, dir, setting string
		cli                []string
		want               CLIChoice
		wantErr            string
	}{
		{"site version", old, "", cli, CLIChoice{"8.2", "old.test"}, ""},
		{"site subdirectory", filepath.Join(old, "public"), "8.3", cli, CLIChoice{"8.2", "old.test"}, ""},
		{"site version without a CLI", nocli, "8.3", cli, CLIChoice{}, "PHP 8.4 for nocli.test is not installed"},
		{"outside a site uses the setting", outside, "8.2", cli, CLIChoice{"8.2", ""}, ""},
		{"setting without a CLI uses the newest", outside, "8.4", cli, CLIChoice{"8.3", ""}, ""},
		{"empty setting uses the newest", outside, "", cli, CLIChoice{"8.3", ""}, ""},
		{"site without a PHP version uses the default", static, "8.2", cli, CLIChoice{"8.2", "static.test"}, ""},
		{"no CLI installed", outside, "8.3", nil, CLIChoice{}, "no PHP version with a CLI is installed"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := CLIFor(c.dir, sites, c.setting, c.cli)
			if c.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), c.wantErr) {
					t.Fatalf("CLIFor = %+v, %v; want error %q", got, err, c.wantErr)
				}
				return
			}
			if err != nil || got != c.want {
				t.Fatalf("CLIFor = %+v, %v; want %+v", got, err, c.want)
			}
		})
	}
}

func TestDefaultVersion(t *testing.T) {
	installed := []string{"8.4", "8.3"}
	cases := []struct {
		setting   string
		installed []string
		want      string
	}{
		{"8.3", installed, "8.3"},
		{"", installed, "8.4"},
		{"8.1", installed, "8.4"},
		{"8.3", nil, ""},
	}
	for _, c := range cases {
		if got := DefaultVersion(c.setting, c.installed); got != c.want {
			t.Errorf("DefaultVersion(%q, %v) = %q, want %q", c.setting, c.installed, got, c.want)
		}
	}
}

// fakePHP installs ver under root, with a CLI binary when cli is true.
func fakePHP(t *testing.T, root, ver string, cli bool) {
	t.Helper()
	mkdirs(t, PHPDir(ver, root))
	if err := os.WriteFile(FPMBinary(ver, root), nil, 0755); err != nil {
		t.Fatal(err)
	}
	if cli {
		if err := os.WriteFile(filepath.Join(PHPDir(ver, root), "php"), nil, 0755); err != nil {
			t.Fatal(err)
		}
	}
}

func TestEnsureCLIShim(t *testing.T) {
	root := t.TempDir()
	fakePHP(t, root, "8.3", true)
	fakePHP(t, root, "8.4", false)
	if err := EnsureCLIShim(root); err != nil {
		t.Fatalf("EnsureCLIShim: %v", err)
	}
	shim := filepath.Join(paths.BinDir(root), "php")
	out, err := exec.Command(shim, "artisan", "migrate").Output()
	if err != nil || strings.TrimSpace(string(out)) != "artisan migrate" {
		t.Fatalf("bin/php artisan migrate = %q, %v; want devctl php-shim to get the args", out, err)
	}

	if err := os.Remove(filepath.Join(PHPDir("8.3", root), "php")); err != nil {
		t.Fatal(err)
	}
	if err := EnsureCLIShim(root); err != nil {
		t.Fatalf("EnsureCLIShim with no CLI: %v", err)
	}
	if _, err := os.Stat(shim); !os.IsNotExist(err) {
		t.Errorf("bin/php still present with no PHP CLI installed (err %v)", err)
	}
}
