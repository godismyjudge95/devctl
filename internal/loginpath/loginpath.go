// Package loginpath reads the PATH that the user's own terminal has.
//
// The daemon starts from launchd or systemd with a short PATH (/usr/bin:/bin),
// so go, npm, and Homebrew tools are not found in worker commands. The user
// sets PATH in shell startup files (~/.zprofile, ~/.zshrc, ~/.bashrc), so
// devctl asks an interactive login shell for it.
package loginpath

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	startMarker = "__DEVCTL_LOGIN_ENV_START__"
	endMarker   = "__DEVCTL_LOGIN_ENV_END__"
	// timeout bounds a slow or stuck shell startup file.
	timeout = 10 * time.Second
	// cacheFor is how long a PATH is used before the shell runs again, so a
	// tool installed later is found without a daemon restart.
	cacheFor = time.Minute
)

var (
	mu          sync.Mutex
	cached      string
	cachedShell string
	expires     time.Time
)

// Get returns the PATH of the user's interactive login shell, or "" when it
// cannot be read. It caches the value of each shell for a minute.
func Get() string {
	shell := Shell()
	mu.Lock()
	defer mu.Unlock()
	if shell == cachedShell && time.Now().Before(expires) {
		return cached
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cached, _ = Lookup(ctx, shell)
	cachedShell = shell
	expires = time.Now().Add(cacheFor)
	return cached
}

// Lookup runs shell as an interactive login shell and returns the PATH it
// ends up with. Startup files may print text; only the env between the
// markers counts.
func Lookup(ctx context.Context, shell string) (string, error) {
	script := "echo " + startMarker + "; /usr/bin/env; echo " + endMarker
	cmd := exec.CommandContext(ctx, shell, "-i", "-l", "-c", script)
	cmd.Stdin = nil // /dev/null: a startup file that reads input gets EOF
	cmd.Env = append(os.Environ(), "TERM=dumb")
	// A new session has no controlling terminal, so the interactive shell
	// cannot stop on terminal input or output.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if path, ok := parse(out); ok {
		return path, nil
	}
	if err == nil {
		err = errors.New("no PATH in the shell output")
	}
	return "", err
}

func parse(out []byte) (string, bool) {
	_, rest, ok := bytes.Cut(out, []byte(startMarker+"\n"))
	if !ok {
		return "", false
	}
	env, _, ok := bytes.Cut(rest, []byte(endMarker))
	if !ok {
		return "", false
	}
	for _, line := range strings.Split(string(env), "\n") {
		if v, ok := strings.CutPrefix(line, "PATH="); ok && v != "" {
			return v, true
		}
	}
	return "", false
}

// Shell is the user's login shell: $SHELL, else the user database, else
// the platform default.
func Shell() string {
	if s := os.Getenv("SHELL"); filepath.IsAbs(s) {
		return s
	}
	if u, err := user.Current(); err == nil {
		if s := userShell(u.Username); s != "" {
			return s
		}
	}
	if runtime.GOOS == "darwin" {
		return "/bin/zsh"
	}
	return "/bin/sh"
}

func userShell(name string) string {
	if runtime.GOOS == "darwin" {
		out, err := exec.Command("dscl", ".", "-read", "/Users/"+name, "UserShell").Output()
		if err != nil {
			return ""
		}
		_, s, _ := strings.Cut(strings.TrimSpace(string(out)), ":")
		return strings.TrimSpace(s)
	}
	data, err := os.ReadFile("/etc/passwd")
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Split(line, ":")
		if len(f) >= 7 && f[0] == name {
			return f[6]
		}
	}
	return ""
}

// Join puts the dirs of each PATH in order and drops repeated and empty
// dirs.
func Join(paths ...string) string {
	seen := map[string]bool{}
	var out []string
	for _, p := range paths {
		for _, dir := range filepath.SplitList(p) {
			if dir == "" || seen[dir] {
				continue
			}
			seen[dir] = true
			out = append(out, dir)
		}
	}
	return strings.Join(out, string(os.PathListSeparator))
}
