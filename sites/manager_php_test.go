package sites

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/danielgormly/devctl/db"
	dbq "github.com/danielgormly/devctl/db/queries"
	"github.com/danielgormly/devctl/php"
)

func TestCreate_EmptyPHPVersionUsesTheDefaultSetting(t *testing.T) {
	root := t.TempDir()
	for _, ver := range []string{"8.2", "8.4"} {
		if err := os.MkdirAll(php.PHPDir(ver, root), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(php.FPMBinary(ver, root), nil, 0755); err != nil {
			t.Fatal(err)
		}
	}
	sqlDB, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	m := NewManager(sqlDB, NewCaddyClient("http://127.0.0.1:1"), root)
	ctx := context.Background()

	cases := []struct{ setting, want string }{
		{"", "8.4"},
		{"8.2", "8.2"},
		{"8.1", "8.4"},
	}
	for i, c := range cases {
		if err := dbq.New(sqlDB).SetSetting(ctx, dbq.SetSettingParams{Key: "default_php_version", Value: c.setting}); err != nil {
			t.Fatal(err)
		}
		site, err := m.Create(ctx, CreateSiteInput{
			Domain:   "app" + string(rune('a'+i)) + ".test",
			RootPath: t.TempDir(),
			HTTPS:    true,
		})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if site.PhpVersion != c.want {
			t.Errorf("default_php_version %q: site PHP = %q, want %q", c.setting, site.PhpVersion, c.want)
		}
	}
}
