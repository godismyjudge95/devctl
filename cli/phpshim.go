package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"
	"time"
)

const phpShimWait = 15 * time.Second

// RunPHPShim is the body of bin/php: devctl php-shim [args...]. It asks the
// daemon which PHP CLI runs in the cwd and replaces this process with it.
func RunPHPShim(args []string) error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	cli, err := waitForPHPCLI(NewClient(addrFromEnv()), dir, phpShimWait, os.Stderr)
	if err != nil {
		return err
	}
	return syscall.Exec(cli.Bin, append([]string{cli.Bin}, args...), os.Environ())
}

// waitForPHPCLI retries while the daemon refuses connections, as it does
// while it restarts after a self-update. It writes one line to stderr the
// first time it waits.
func waitForPHPCLI(c *Client, dir string, timeout time.Duration, stderr io.Writer) (PHPCLI, error) {
	deadline := time.Now().Add(timeout)
	waited := false
	for {
		cli, err := c.GetPHPCLI(dir)
		if !errors.Is(err, syscall.ECONNREFUSED) {
			return cli, err
		}
		if time.Now().After(deadline) {
			return PHPCLI{}, errors.New("the daemon is not running. Start it, or run a versioned binary such as php8.4.")
		}
		if !waited {
			fmt.Fprintln(stderr, "devctl: waiting for the devctl daemon...")
			waited = true
		}
		time.Sleep(100 * time.Millisecond)
	}
}
