package cli

import (
	"fmt"
	"github.com/danielgormly/devctl/paths"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const skillDir = ".agents/skills/devctl-cli"
const skillFile = "SKILL.md"

func init() {
	Register(&Cmd{
		Name:        "devctl:skill",
		MCP:         MCPHidden,
		Description: "Generate the agent skill and refresh the <devctl> block in AGENTS.md",
		Usage:       "[--output=path]",
		Flags: []FlagDef{
			{
				Name:        "output",
				Default:     "~/.agents/skills/devctl-cli/SKILL.md",
				Description: "Path to write the skill file",
			},
		},
		Examples: []string{
			"devctl devctl:skill",
			"devctl devctl:skill --output=/custom/path/SKILL.md",
		},
		Handler: func(c *Client, args []string, jsonMode bool) error {
			outputPath := ""
			for _, a := range args {
				if strings.HasPrefix(a, "--output=") {
					outputPath = strings.TrimPrefix(a, "--output=")
				}
			}
			if outputPath == "" {
				home, err := userHome()
				if err != nil {
					return fmt.Errorf("cannot determine home directory: %w", err)
				}
				outputPath = filepath.Join(home, skillDir, skillFile)
			}
			// Expand ~ manually if needed
			if strings.HasPrefix(outputPath, "~/") {
				home, err := userHome()
				if err != nil {
					return fmt.Errorf("cannot determine home directory: %w", err)
				}
				outputPath = filepath.Join(home, outputPath[2:])
			}

			if err := WriteSkill(outputPath); err != nil {
				return err
			}
			if err := UpdateAgentsFile(); err != nil {
				return err
			}
			if jsonMode {
				agentsPath, _ := defaultAgentsPath()
				PrintJSON(map[string]string{"status": "ok", "path": outputPath, "agents": agentsPath})
				return nil
			}
			PrintOK("Skill written to " + outputPath)
			if agentsPath, err := defaultAgentsPath(); err == nil {
				if _, err := os.Stat(agentsPath); err == nil {
					PrintOK("Updated <devctl> block in " + agentsPath)
				}
			}
			return nil
		},
	})
}

// DefaultSkillPath returns the default path for the CLI skill file.
func DefaultSkillPath() (string, error) {
	home, err := userHome()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, skillDir, skillFile), nil
}

// SkillInstalled reports whether the CLI skill file already exists.
func SkillInstalled() bool {
	path, err := DefaultSkillPath()
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}

// WriteSkill generates the SKILL.md at the given path, creating parent dirs.
// When running as root with SUDO_USER set (i.e. under sudo), it chowns the
// newly created directories and the file to SUDO_USER's uid/gid so the skill
// is not left root-owned inside the user's home directory.
func WriteSkill(outputPath string) error {
	dir := filepath.Dir(outputPath)

	// Record the first directory that does not yet exist so we can chown
	// the entire newly created subtree after MkdirAll.
	newRoot := firstMissingDir(dir)

	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create skill directory: %w", err)
	}
	content := generateSkillContent()
	if err := os.WriteFile(outputPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("write skill file: %w", err)
	}

	// Fix ownership when invoked under sudo so files are owned by the real
	// user, not root.
	if err := chownToSudoUser(outputPath, newRoot); err != nil {
		return fmt.Errorf("chown skill: %w", err)
	}
	return nil
}

// firstMissingDir returns the first path component of p (deepest ancestor
// that does not yet exist). Returns "" when p already exists. Used to track
// which directories WriteSkill is about to create so they can be chowned.
func firstMissingDir(p string) string {
	if _, err := os.Stat(p); err == nil {
		return "" // already exists
	}
	ancestor := p
	for {
		parent := filepath.Dir(ancestor)
		if parent == ancestor {
			// Reached the filesystem root — everything is new.
			return p
		}
		if _, err := os.Stat(parent); err == nil {
			// parent exists, ancestor does not → ancestor is the first new dir.
			return ancestor
		}
		ancestor = parent
	}
}

// chownToSudoUser chowns path and, if newRoot is non-empty, the entire
// directory tree rooted at newRoot, to SUDO_USER's uid/gid.
// It is a no-op when not running as root or when SUDO_USER is not set.
func chownToSudoUser(path, newRoot string) error {
	if os.Getuid() != 0 {
		return nil
	}
	sudoUser := os.Getenv("SUDO_USER")
	if sudoUser == "" {
		return nil
	}
	u, err := user.Lookup(sudoUser)
	if err != nil {
		return fmt.Errorf("lookup SUDO_USER %q: %w", sudoUser, err)
	}
	uid, err := strconv.Atoi(u.Uid)
	if err != nil {
		return fmt.Errorf("parse uid for %q: %w", sudoUser, err)
	}
	gid, err := strconv.Atoi(u.Gid)
	if err != nil {
		return fmt.Errorf("parse gid for %q: %w", sudoUser, err)
	}

	// Chown the newly created directory tree (covers all intermediate dirs).
	if newRoot != "" {
		if err := filepath.Walk(newRoot, func(p string, _ os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			return os.Chown(p, uid, gid)
		}); err != nil {
			return fmt.Errorf("chown directory tree %q: %w", newRoot, err)
		}
	}

	// Always chown the file itself (handles the case where the dir already existed).
	return os.Chown(path, uid, gid)
}

// UpdateSkillIfInstalled silently regenerates the skill file if it exists
// and refreshes the <devctl> block in AGENTS.md when that file is present.
// Safe to call in a goroutine on daemon startup.
func UpdateSkillIfInstalled() {
	path, err := DefaultSkillPath()
	if err == nil {
		if _, err := os.Stat(path); err == nil {
			_ = WriteSkill(path)
		}
	}
	_ = UpdateAgentsFile()
}

// generateSkillContent builds the SKILL.md content from the command registry.
func generateSkillContent() string {
	now := time.Now().Format("2006-01-02")
	var sb strings.Builder
	sb.WriteString("---\n")
	sb.WriteString("name: devctl-cli\n")
	sb.WriteString("description: \"Use this skill for local PHP sites, artisan, composer, mysql, psql, wp-cli, Redis/Valkey, Mailpit, logs, *.test URLs, service credentials, and git worktrees. A separate workspace or branch checkout is devctl sites:worktree:add. Covers the devctl CLI (colon commands like sites:list and services:credentials), wrapper binaries, and the Caddy stack. Do not use DDEV, Sail, Herd, or Valet.\"\n")
	sb.WriteString("compatibility: opencode\n")
	sb.WriteString("---\n\n")
	sb.WriteString("<devctl>\n")
	sb.WriteString("<!-- Auto-generated by `devctl devctl:skill` on " + now + ". Do not edit inside this block. -->\n\n")
	sb.WriteString(generateEnvGuide())
	sb.WriteString("\n## MCP\n\n")
	sb.WriteString("`devctl mcp` is an MCP server (stdio) with the same commands, grouped into a few tools. Each tool has `action=help`.\n")
	sb.WriteString("`devctl mcp:install` prints the config for Claude Code, Cursor, OpenCode, Zed, and VS Code. `--write` adds it.\n\n")
	sb.WriteString(generateCommandCatalog())
	sb.WriteString("</devctl>\n")
	return sb.String()
}

func generateEnvGuide() string {
	bin := serverBinDir()
	var sb strings.Builder
	sb.WriteString("# Local PHP environment (devctl)\n\n")
	sb.WriteString("The directory name `ddev` is not the DDEV product. Do not run `ddev` commands.\n")
	sb.WriteString("Do not use Laravel Sail, Laravel Herd, Valet, or Docker Compose for this PHP stack.\n\n")
	sb.WriteString("This machine uses **devctl**. Command names use a colon: `devctl sites:list`.\n")
	sb.WriteString("Space form (`devctl sites list`) is wrong.\n\n")
	sb.WriteString("`php` on PATH is `" + bin + "/php`. In a site directory it runs the PHP version set for that site. Outside a site it runs the `default_php_version` setting, or the newest installed version when the setting is empty. It needs the devctl daemon running. You may call that path directly.\n\n")
	sb.WriteString("## First commands\n\n")
	sb.WriteString("```sh\n")
	sb.WriteString("devctl sites:list --json\n")
	sb.WriteString("devctl sites:get <domain>\n")
	sb.WriteString("devctl services:list --json\n")
	sb.WriteString("devctl services:credentials <service-id>\n")
	sb.WriteString("devctl logs:list\n")
	sb.WriteString("devctl logs:tail <log-id>\n")
	sb.WriteString("```\n\n")
	sb.WriteString("If a `.test` site, PHP, or a service misbehaves, run `devctl doctor` first. `devctl doctor:fix` applies the safe fixes.\n\n")
	sb.WriteString("Get database and Redis passwords with `devctl services:credentials`.\n")
	sb.WriteString("Do not invent host, port, or password.\n\n")
	sb.WriteString("## PHP and Artisan\n\n")
	sb.WriteString("Run Artisan from the application root (often `web/` in a monorepo).\n")
	sb.WriteString("Do not run `php artisan serve`. The site is already `https://<name>.test`.\n\n")
	sb.WriteString("```sh\n")
	sb.WriteString("php artisan <command>\n")
	sb.WriteString(bin + "/php artisan <command>\n")
	sb.WriteString("```\n\n")
	sb.WriteString("## Database, Redis, WordPress\n\n")
	sb.WriteString("Use `" + bin + "/mysql`, `" + bin + "/psql`, and `" + bin + "/wp`.\n")
	sb.WriteString("Redis CLI is `valkey-cli`. `redis-cli` exists only if that symlink is present.\n\n")
	sb.WriteString("In a site directory, `devctl db:connection` prints the site database from its `.env`.\n")
	sb.WriteString("`db:*` commands take `<engine> <name>`. In a site directory both default to `DB_CONNECTION` and `DB_DATABASE`.\n\n")
	sb.WriteString("```sh\n")
	sb.WriteString("devctl db:query \"SELECT COUNT(*) FROM users\" --json\n")
	sb.WriteString("devctl db:export > dump.sql\n")
	sb.WriteString("devctl db:import mysql shop dump.sql.gz --create\n")
	sb.WriteString("```\n\n")
	sb.WriteString("## Node\n\n")
	sb.WriteString("`node`, `npm`, and `npx` in `" + bin + "` use the Node version of the project in the cwd: `.nvmrc`, then `.node-version`, then `package.json` `engines.node`.\n")
	sb.WriteString("Without a version file they use the newest installed LTS. Install versions with `devctl node:install <version>`. Do not run `nvm use`.\n\n")
	sb.WriteString("## Workers\n\n")
	sb.WriteString("devctl keeps server, queue, horizon, schedule, vite, and custom processes running for a site and restarts them when they crash. ")
	sb.WriteString("Use `devctl workers:add <domain> queue` instead of a long-running `php artisan queue:work` or `npm run dev` in a shell. Read output with `devctl workers:logs <domain> <type>`. ")
	sb.WriteString("Workers get the PATH of the user's login shell, so `go` and Homebrew tools work without a PATH prefix. ")
	sb.WriteString("In a Laravel Go app (`go.mod` requires `go.laravel.com`), `queue` and `schedule` run `go run . queue:work` and `go run . schedule:work`, and `server` runs `go run . serve` on the port of the site's proxy.\n\n")
	sb.WriteString("## Project config\n\n")
	sb.WriteString("When the `project_config_enabled` setting is on, a `.devctl.yaml` in the site root (and an uncommitted `.devctl.local.yaml` on top) sets the site's `php`, `node`, `public_dir`, `app_dir` (where workers run), `proxy`, `https`, `cors`, `aliases`, `spx`, `workers`, and the `services` it needs. ")
	sb.WriteString("devctl applies it within a few seconds of a change. Edit that file, not `sites:php` or `workers:add`, for the values it sets. `devctl sites:config:init <domain>` writes one from the current settings.\n\n")
	sb.WriteString("## Proxy sites\n\n")
	sb.WriteString("A `.test` name with HTTPS for a dev server on a local port (Vite, Node, Go) is `devctl sites:proxy <name>.test http://localhost:<port>`. ")
	sb.WriteString("WebSockets pass through. Do not edit the Caddy config. Remove it with `devctl sites:proxy:rm <name>.test`. ")
	sb.WriteString("`sites:proxy` on an existing PHP site makes it a proxy site and keeps its directory and workers; `sites:proxy:rm` makes it a PHP site again.\n\n")
	sb.WriteString("## Tailnet\n\n")
	sb.WriteString("A phone on the Tailscale tailnet cannot resolve `*.test`. `devctl sites:tailnet <domain> [--port=443]` serves the site with HTTPS on this machine's tailnet name; keep the app server on 127.0.0.1. Stop it with `devctl sites:tailnet:rm <domain>`.\n\n")
	sb.WriteString("## Browser TLS\n\n")
	sb.WriteString("Caddy uses an internal CA. For `https://*.test`, ignore certificate errors.\n\n")
	sb.WriteString("## New projects\n\n")
	sb.WriteString("A new project is `devctl sites:new <name> --template=<laravel|statamic|wordpress|php>`.\n")
	sb.WriteString("It creates the directory in the sites root, the database, and `.env`, and serves `https://<name>.test`.\n")
	sb.WriteString("Do not run `laravel new`, `statamic new`, or `wp core download` yourself for a new site.\n\n")
	sb.WriteString("```sh\n")
	sb.WriteString("devctl sites:new shop --template=laravel --starter-kit=react --database=mysql --json\n")
	sb.WriteString("```\n\n")
	sb.WriteString("## Worktrees\n\n")
	sb.WriteString("A separate workspace for one branch is `devctl sites:worktree:add`.\n")
	sb.WriteString("Do not run `git worktree add` yourself.\n")
	sb.WriteString("Do not read the devctl source, binary, or SQLite database.\n\n")
	sb.WriteString("```sh\n")
	sb.WriteString("devctl sites:worktree:add <parent-domain> <branch>\n")
	sb.WriteString("devctl sites:worktree:add <parent-domain> <new-branch> --create\n")
	sb.WriteString("```\n\n")
	sb.WriteString("`<parent-domain>` is the site domain (for example `tools.infomedia.test`), an id, or `.` for the current directory.\n")
	sb.WriteString("`--create` makes the branch from the parent's current HEAD.\n\n")
	sb.WriteString("The new site is a sibling directory.\n")
	sb.WriteString("Its domain is `{parent-dir}-{branch-slug}.test`.\n")
	sb.WriteString("`feature/chatbots` on `tools.infomedia` becomes `https://tools.infomedia-feature-chatbots.test`.\n\n")
	sb.WriteString("`.env` is copied and the hostname is rewritten.\n")
	sb.WriteString("The database stays the parent's database.\n")
	sb.WriteString("`vendor/` and `node_modules/` are copied only when `composer.lock` or the JS lockfile matches the parent.\n")
	sb.WriteString("If either directory is missing, install dependencies in the worktree.\n")
	sb.WriteString("`auth.json` is not copied. Copy it from the parent when Composer asks for credentials.\n\n")
	sb.WriteString("## Never\n\n")
	sb.WriteString("- `ddev …`\n")
	sb.WriteString("- `php artisan serve`\n")
	sb.WriteString("- `./vendor/bin/sail`\n")
	sb.WriteString("- `*.ddev.site` URLs\n")
	return sb.String()
}

func generateCommandCatalog() string {
	groups := map[string][]*Cmd{}
	var namespaces []string
	for _, cmd := range All() {
		parts := strings.SplitN(cmd.Name, ":", 2)
		ns := parts[0]
		if _, ok := groups[ns]; !ok {
			namespaces = append(namespaces, ns)
		}
		groups[ns] = append(groups[ns], cmd)
	}

	nsOrder := []string{
		"services", "sites", "php", "logs", "dumps", "requests", "spx", "mail",
		"dns", "tls", "settings", "helpers", "node", "workers", "postgres", "db", "elevate", "doctor", "mcp", "devctl",
	}
	seen := map[string]bool{}
	var ordered []string
	for _, ns := range nsOrder {
		if _, ok := groups[ns]; ok {
			ordered = append(ordered, ns)
			seen[ns] = true
		}
	}
	for _, ns := range namespaces {
		if !seen[ns] {
			ordered = append(ordered, ns)
		}
	}

	var sb strings.Builder
	sb.WriteString("## Global flags\n\n")
	sb.WriteString("- `--json` — machine-readable JSON output\n")
	sb.WriteString("- `--addr=host:port` — daemon address (default `127.0.0.1:4000` or `$DEVCTL_ADDR`)\n\n")
	sb.WriteString("Run `devctl <command> --help` only when a flag is missing from this list.\n\n")

	for _, ns := range ordered {
		sb.WriteString("## " + ns + ": commands\n\n")
		for _, cmd := range groups[ns] {
			usage := ""
			if cmd.Usage != "" {
				usage = " " + cmd.Usage
			}
			sb.WriteString(fmt.Sprintf("- `devctl %s%s` — %s\n", cmd.Name, usage, cmd.Description))
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

func serverBinDir() string {
	if r := strings.TrimSpace(os.Getenv("DEVCTL_SERVER_ROOT")); r != "" {
		return filepath.Join(r, "bin")
	}
	home, err := userHome()
	if err != nil {
		return paths.BinDir(paths.DefaultServerRoot(""))
	}
	return paths.BinDir(paths.DefaultServerRoot(home))
}

func userHome() (string, error) {
	// Prefer SUDO_USER's home when running under sudo
	if sudoUser := os.Getenv("SUDO_USER"); sudoUser != "" {
		// Look up the real user's home
		homeBase := "/home/" + sudoUser
		if _, err := os.Stat(homeBase); err == nil {
			return homeBase, nil
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return home, nil
}
