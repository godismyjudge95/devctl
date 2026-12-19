package loginpath

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// fakeShell writes a shell that prints body for any arguments.
func fakeShell(t *testing.T, body string) string {
	t.Helper()
	sh := filepath.Join(t.TempDir(), "fakesh")
	if err := os.WriteFile(sh, []byte("#!/bin/sh\n"+body), 0755); err != nil {
		t.Fatal(err)
	}
	return sh
}

func TestLookup_ReadsPATHBetweenMarkersOnly(t *testing.T) {
	sh := fakeShell(t, `
echo "PATH=/from/a/banner"
echo `+startMarker+`
echo "HOME=/home/x"
echo "PATH=/opt/go/bin:/usr/bin"
echo `+endMarker+`
echo "PATH=/after/end"
`)
	got, err := Lookup(context.Background(), sh)
	if err != nil {
		t.Fatal(err)
	}
	if got != "/opt/go/bin:/usr/bin" {
		t.Errorf("Lookup = %q", got)
	}
}

func TestLookup_PassesInteractiveLoginFlags(t *testing.T) {
	sh := fakeShell(t, `[ "$1 $2 $3" = "-i -l -c" ] && exec /bin/sh -c "$4"`)
	got, err := Lookup(context.Background(), sh)
	if err != nil {
		t.Fatal(err)
	}
	if got != os.Getenv("PATH") {
		t.Errorf("Lookup = %q, want this process's PATH %q", got, os.Getenv("PATH"))
	}
}

func TestLookup_ErrorWithoutMarkers(t *testing.T) {
	sh := fakeShell(t, "echo PATH=/usr/bin\nexit 1\n")
	if got, err := Lookup(context.Background(), sh); err == nil || got != "" {
		t.Errorf("Lookup = %q, %v; want an error", got, err)
	}
}

func TestLookup_StuckShellTimesOut(t *testing.T) {
	sh := fakeShell(t, "sleep 30\n")
	ctx, cancel := context.WithTimeout(context.Background(), 200*1e6)
	defer cancel()
	if _, err := Lookup(ctx, sh); err == nil {
		t.Error("Lookup of a stuck shell returned no error")
	}
}

func TestJoin_KeepsOrderAndDropsRepeats(t *testing.T) {
	got := Join("/devctl/bin", "/opt/homebrew/bin:/usr/bin::/devctl/bin", "", "/usr/bin:/bin")
	if want := "/devctl/bin:/opt/homebrew/bin:/usr/bin:/bin"; got != want {
		t.Errorf("Join = %q, want %q", got, want)
	}
}
