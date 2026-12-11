package api

import "testing"

func TestCheckPHPVersion(t *testing.T) {
	for in, want := range map[string]string{"": "", "8.4": "8.4", " 8.6 ": "8.6", "8.1": "8.1"} {
		if got, err := checkPHPVersion(in); err != nil || got != want {
			t.Errorf("checkPHPVersion(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"8,4", "8", "8.4.1", "php8.4", "latest"} {
		if _, err := checkPHPVersion(in); err == nil {
			t.Errorf("checkPHPVersion(%q) accepted; want an error", in)
		}
	}
}
