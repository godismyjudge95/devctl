package api

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/danielgormly/devctl/doctor"
	"github.com/danielgormly/devctl/internal/loginpath"
	"github.com/danielgormly/devctl/paths"
	"github.com/danielgormly/devctl/sites"
	"github.com/danielgormly/devctl/workers"
)

// checkGoToolchain checks that the workers of Laravel Go sites find a go
// command, as new as the go line of each app's go.mod.
func (s *Server) checkGoToolchain(ctx context.Context) doctor.Finding {
	all, err := s.queries.GetUserSites(ctx)
	if err != nil {
		return doctor.Failf("", "Cannot list sites: %v", err)
	}
	type goSite struct{ domain, want string }
	var goSites []goSite
	for _, site := range all {
		if site.RootPath == "" {
			continue
		}
		dir := filepath.Join(site.RootPath, sites.AppDirFromSettings(site.Settings))
		if workers.DetectApp(dir) == workers.AppLaravelGo {
			goSites = append(goSites, goSite{site.Domain, goModGoVersion(dir)})
		}
	}
	if len(goSites) == 0 {
		return doctor.Okf("No Laravel Go sites")
	}

	const remedy = "Install Go (https://go.dev/dl) and add it to PATH in your shell startup file"
	path := loginpath.Join(paths.BinDir(s.serverRoot), loginpath.Get(), os.Getenv("PATH"))
	goBin := lookPathIn("go", path)
	if goBin == "" {
		return doctor.Failf(remedy, "%d Laravel Go sites, and workers find no go command on PATH", len(goSites))
	}
	cmd := exec.CommandContext(ctx, goBin, "env", "GOVERSION")
	cmd.Env = append(os.Environ(), "PATH="+path)
	out, err := cmd.Output()
	if err != nil {
		return doctor.Failf(remedy, "%s env GOVERSION failed: %v", goBin, err)
	}
	have := strings.TrimPrefix(strings.TrimSpace(string(out)), "go")

	var old []string
	for _, gs := range goSites {
		if gs.want != "" && versionLess(have, gs.want) {
			old = append(old, gs.domain+" needs go "+gs.want)
		}
	}
	if len(old) > 0 {
		f := doctor.Warnf(remedy, "go %s (%s) is older than %d Laravel Go sites need. go downloads a newer toolchain only while GOTOOLCHAIN allows it", have, goBin, len(old))
		f.Details = old
		return f
	}
	return doctor.Okf("go %s (%s) for %d Laravel Go sites", have, goBin, len(goSites))
}

// goModGoVersion is the go line of the go.mod in dir ("1.27"), or "".
func goModGoVersion(dir string) string {
	f, err := os.Open(filepath.Join(dir, "go.mod"))
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if fields := strings.Fields(sc.Text()); len(fields) == 2 && fields[0] == "go" {
			return fields[1]
		}
	}
	return ""
}

// lookPathIn finds an executable name in the dirs of path, or returns "".
func lookPathIn(name, path string) string {
	for _, dir := range filepath.SplitList(path) {
		p := filepath.Join(dir, name)
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() && fi.Mode()&0111 != 0 {
			return p
		}
	}
	return ""
}

// versionLess compares dotted Go versions: 1.26.3 < 1.27 < 1.27.0 < 1.27.1.
// Pre-release suffixes (rc1) are ignored.
func versionLess(a, b string) bool {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) || i < len(bs); i++ {
		if i >= len(as) {
			return true
		}
		if i >= len(bs) {
			return false
		}
		x, y := leadingInt(as[i]), leadingInt(bs[i])
		if x != y {
			return x < y
		}
	}
	return false
}

func leadingInt(s string) int {
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	n, _ := strconv.Atoi(s[:end])
	return n
}
