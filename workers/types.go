// Package workers runs background processes for sites (queue workers, the
// scheduler, an app server, Vite, custom commands) under the services
// supervisor.
package workers

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/danielgormly/devctl/node"
	"github.com/danielgormly/devctl/paths"
	"github.com/danielgormly/devctl/sites"
)

// Type names a kind of worker.
type Type string

// runtime is what a worker type runs its args with.
type runtime int

const (
	runtimeLaravel runtime = iota // a console command of the Laravel app (PHP or Go)
	runtimeNode                   // fnm exec with the site's Node version
	runtimeShell                  // /bin/sh -c <command>
)

// App is the kind of Laravel app in a worker's directory.
type App string

const (
	AppNone       App = ""
	AppLaravelPHP App = "laravel"    // has an artisan file
	AppLaravelGo  App = "laravel-go" // go.mod requires go.laravel.com
)

type kind struct {
	label   string
	runtime runtime
	// console is the Laravel console command: php artisan <console>, or
	// go run . <console>.
	console string
	// apps limits a Laravel worker to these apps. Empty allows both.
	apps []App
	// args are the Node command of a Node worker.
	args []string
	// multiple allows more than one worker of this type on a site.
	multiple bool
	// commandOptional lets a command replace the default one. The worker
	// keeps its type, so it still gets its environment (SERVER_PORT).
	commandOptional bool
}

var kinds = map[Type]kind{
	"queue":    {label: "Queue", runtime: runtimeLaravel, console: "queue:work"},
	"horizon":  {label: "Horizon", runtime: runtimeLaravel, console: "horizon", apps: []App{AppLaravelPHP}},
	"schedule": {label: "Scheduler", runtime: runtimeLaravel, console: "schedule:work"},
	// PHP-FPM serves a PHP app, so only a Go app has a server worker.
	"server": {label: "Server", runtime: runtimeLaravel, console: "serve", apps: []App{AppLaravelGo}, commandOptional: true},
	"vite":   {label: "Vite", runtime: runtimeNode, args: []string{"npm", "run", "dev"}},
	"custom": {label: "Custom", runtime: runtimeShell, multiple: true},
}

// Types lists the worker types in display order.
var Types = []Type{"server", "queue", "horizon", "schedule", "vite", "custom"}

// ErrInvalid marks a request the caller must fix (unknown type, bad command).
var ErrInvalid = errors.New("invalid worker")

// Validate checks the type and that only custom and server workers carry a
// command.
func Validate(t Type, command string) error {
	k, ok := kinds[t]
	if !ok {
		return fmt.Errorf("%w: unknown type %q (use %s)", ErrInvalid, t, typeList())
	}
	command = strings.TrimSpace(command)
	switch {
	case k.runtime == runtimeShell && command == "":
		return fmt.Errorf("%w: a %s worker needs a command", ErrInvalid, t)
	case k.runtime != runtimeShell && !k.commandOptional && command != "":
		return fmt.Errorf("%w: a %s worker runs %q and takes no command; use a custom worker", ErrInvalid, t, defaultCommand(k))
	}
	return nil
}

// Multiple reports whether a site may have more than one worker of type t.
func (t Type) Multiple() bool { return kinds[t].multiple }

// CommandOptional reports whether a worker of type t may replace its default
// command.
func (t Type) CommandOptional() bool { return kinds[t].commandOptional }

func typeList() string {
	names := make([]string, len(Types))
	for i, t := range Types {
		names[i] = string(t)
	}
	return strings.Join(names, ", ")
}

// DetectApp reports the Laravel app in dir.
func DetectApp(dir string) App {
	if _, err := os.Stat(filepath.Join(dir, "artisan")); err == nil {
		return AppLaravelPHP
	}
	if sites.GoModRequires(dir, "go.laravel.com") {
		return AppLaravelGo
	}
	return AppNone
}

// argv is the full command line for a worker that runs in dir.
func argv(serverRoot, dir, phpVersion string, t Type, command string) ([]string, error) {
	k, ok := kinds[t]
	if !ok {
		return nil, fmt.Errorf("%w: unknown type %q", ErrInvalid, t)
	}
	switch k.runtime {
	case runtimeLaravel:
		app := DetectApp(dir)
		if app == AppNone {
			return nil, fmt.Errorf("%s has no artisan file and no go.mod that requires go.laravel.com; a %s worker needs a Laravel app", dir, t)
		}
		if len(k.apps) > 0 && !slices.Contains(k.apps, app) {
			return nil, fmt.Errorf("a %s worker needs a %s app; %s has a %s app", t, appNames(k.apps), dir, app)
		}
		if command != "" {
			return []string{"/bin/sh", "-c", command}, nil
		}
		if app == AppLaravelGo {
			// The shell finds go on the worker PATH, not the daemon's.
			return []string{"/bin/sh", "-c", "exec go run . " + k.console}, nil
		}
		php := filepath.Join(paths.BinDir(serverRoot), "php"+phpVersion)
		if _, err := os.Stat(php); err != nil {
			return nil, fmt.Errorf("PHP %s is not installed. Install it on the PHP page", phpVersion)
		}
		return []string{php, "artisan", k.console}, nil
	case runtimeNode:
		return node.Command(serverRoot, dir, k.args...)
	default:
		return []string{"/bin/sh", "-c", command}, nil
	}
}

func appNames(apps []App) string {
	names := make([]string, len(apps))
	for i, a := range apps {
		names[i] = string(a)
	}
	return strings.Join(names, " or ")
}

// display is the command a person would type in dir to run the worker by
// hand.
func display(t Type, dir, phpVersion, command string) string {
	k := kinds[t]
	switch {
	case command != "":
		return command
	case k.runtime == runtimeLaravel && DetectApp(dir) == AppLaravelGo:
		return "go run . " + k.console
	case k.runtime == runtimeLaravel:
		return "php" + phpVersion + " artisan " + k.console
	default:
		return defaultCommand(k)
	}
}

// defaultCommand is the command of a worker type without its app.
func defaultCommand(k kind) string {
	if k.runtime == runtimeLaravel {
		return k.console
	}
	return strings.Join(k.args, " ")
}
