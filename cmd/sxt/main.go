// Command sxt manages SSH sessions, file transfers and tunnels in the terminal.
//
// Start sxt without arguments to open the workspace, use -l for a compact
// selector, or pass [user@]alias to connect directly. Use -G with an alias to
// inspect the native SSH settings without contacting a server.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui"
)

// Version and BuildDate are supplied by the release build. A versioned
// go install records its module version in the executable's build info.
var (
	Version   string
	BuildDate string
)

func versionString() string {
	version := Version
	if version == "" {
		version = "v3.2.0-dev"
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" &&
			info.Main.Version != "(devel)" {
			version = info.Main.Version
		}
	}
	if BuildDate != "" {
		return fmt.Sprintf("ssh-x-term version %s (built on %s)", version, BuildDate)
	}
	return "ssh-x-term version " + version
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "sxt:", err)
		os.Exit(1)
	}
}

func run() error {
	list := flag.Bool("l", false, "Choose a saved connection")
	check := flag.Bool("i", false, "Count local profiles without migrating SSH config")
	id := flag.String("c", "", "Connect to a saved profile by ID")
	destination := flag.String("ssh", "", "Connect to an SSH alias")
	system := flag.String(
		"system-config",
		"",
		"Apply a shared SSH configuration after personal rules",
	)
	configFile := flag.String("F", "", "Read an alternate SSH config for a destination")
	test := flag.Bool("test", false, "Test SSH login and disconnect without opening a shell")
	inspect := flag.Bool("G", false, "Print native settings without connecting")
	asUser := flag.String("as", "", "Use a one-time SSH username")
	version := flag.Bool("v", false, "Show version information")
	help := flag.Bool("h", false, "Show help")
	flag.BoolVar(version, "version", false, "Show version information")
	flag.BoolVar(help, "help", false, "Show help")
	flag.Parse()

	switch {
	case *version:
		fmt.Println(versionString())
		return nil
	case *help:
		printHelp()
		return nil
	}

	alias, username := *destination, *asUser
	if alias == "" && flag.NArg() == 1 {
		alias = flag.Arg(0)
		if u, host, ok := strings.Cut(alias, "@"); ok {
			if username != "" || u == "" {
				usageError()
			}
			username, alias = u, host
		}
	} else if flag.NArg() != 0 {
		usageError()
	}
	requestAlias := alias != "" || *configFile != "" || *inspect || username != "" ||
		flag.NArg() != 0
	modes := 0
	for _, selected := range []bool{*check, *list, *id != "", requestAlias} {
		if selected {
			modes++
		}
	}
	if *test && (*inspect || (alias == "" && *id == "")) {
		usageError()
	}
	if modes > 1 || (requestAlias && alias == "") {
		usageError()
	}
	if *system != "" {
		path, err := filepath.Abs(*system)
		if err != nil {
			return err
		}
		*system = path
	}
	if requestAlias {
		return runAlias(alias, username, *configFile, *system, *inspect, *test)
	}
	if *check {
		return runInitialization(*system)
	}

	if *test {
		return runDirectConnect(*id, *system, true)
	}
	logFile, err := openLog()
	if err != nil {
		return err
	}
	defer logFile.Close()
	switch {
	case *id != "":
		return runDirectConnect(*id, *system, false)
	case *list:
		return runQuickConnect(*system)
	default:
		model := ui.NewModel()
		model.SystemConfigPath = *system
		defer model.Close()
		_, err := tea.NewProgram(model, tea.WithAltScreen()).Run()
		return err
	}
}

func usageError() {
	printHelp()
	os.Exit(2)
}

func printHelp() {
	fmt.Print(`SSH-X-Term   SSH sessions, SFTP and tunnels

Usage
  sxt [flags] [[user@]alias]

Options
  -h, --help    Show this help
  -v, --version Show the installed version
  -i            Count profiles without migrating SSH config
  -l            Choose a saved connection
  -c ID         Connect to a local profile by ID
  -F PATH       Read an alternate configuration for an alias
  -system-config PATH  Apply shared SSH defaults after personal rules
  -G            Inspect resolved SSH settings offline
  -test         Test SSH login with saved credentials and disconnect
  -ssh ALIAS    Connect to a destination
  -as USER      Override the username for one connection

Examples
  sxt                     Open the workspace
  sxt -G app              Review the native settings for app
  sxt -test app           Check a real connection without opening a shell
  sxt ops@app             Connect as ops for this session
  sxt -as ops -ssh app    Specify the user and alias separately

https://github.com/eugeniofciuvasile/ssh-x-term
`)
}
