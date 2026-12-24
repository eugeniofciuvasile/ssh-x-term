// Command sxt manages SSH sessions, file transfers and tunnels in the terminal.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/internal/cli"
	"github.com/eugeniofciuvasile/ssh-x-term/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/internal/ui"
)

var (
	// Version is set during build time
	Version = "dev"
	// BuildDate is set during build time
	BuildDate = "unknown"
)

func main() {
	// Parse command-line flags
	listFlag := flag.Bool("l", false, "List and select from saved SSH connections")
	initFlag := flag.Bool("i", false, "Check local profiles without migrating SSH config")
	connectFlag := flag.String("c", "", "Connect directly to a saved connection by ID")
	destination := flag.String("ssh", "", "Resolve and connect to an alias in Go")
	configFile := flag.String("F", "", "Read an alternate SSH config for a destination")
	inspect := flag.Bool("G", false, "Print native settings without connecting")
	asUser := flag.String("as", "", "One-time SSH username")
	versionFlag := flag.Bool("v", false, "Show version information")
	helpFlag := flag.Bool("h", false, "Show help")
	flag.Parse()

	// Handle -v flag for version
	if *versionFlag {
		fmt.Printf("ssh-x-term version %s (built on %s)\n", Version, BuildDate)
		os.Exit(0)
	}

	// Handle -h flag for help
	if *helpFlag {
		printHelp()
		os.Exit(0)
	}

	if *configFile != "" || *inspect || *destination != "" || flag.NArg() != 0 || *asUser != "" {
		alias, username := *destination, *asUser
		if alias == "" && flag.NArg() == 1 {
			alias = flag.Arg(0)
			if u, host, ok := strings.Cut(alias, "@"); ok {
				if username != "" || u == "" {
					fmt.Fprintln(os.Stderr, "Select a single SSH username")
					os.Exit(2)
				}
				username, alias = u, host
			}
		} else if flag.NArg() != 0 {
			printHelp()
			os.Exit(2)
		}
		if *initFlag || *listFlag || *connectFlag != "" || alias == "" {
			printHelp()
			os.Exit(2)
		}
		if err := runAlias(alias, username, *configFile, *inspect); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if *initFlag {
		runInitialization()
		return
	}

	logfilePath := os.Getenv("SSH_X_TERM_LOG")
	if logfilePath == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			log.Fatalf("Unable to get user home directory: %v", err)
		}
		configDir := filepath.Join(homeDir, ".config", "ssh-x-term")
		if err := os.MkdirAll(configDir, 0700); err != nil {
			log.Fatalf("Unable to create config directory: %v", err)
		}
		logfilePath = filepath.Join(configDir, "sxt.log")
	}

	logCloser, err := tea.LogToFile(logfilePath, "")
	if err != nil {
		log.Fatalf("Unable to set Bubble Tea log file: %v", err)
	}
	defer func() {
		if logCloser != nil {
			logCloser.Close()
		}
	}()

	if *connectFlag != "" {
		runDirectConnect(*connectFlag)
		return
	}
	if *listFlag {
		runQuickConnect()
		return
	}

	runApp()
}

func runApp() {
	// Create UI model
	model := ui.NewModel()
	defer model.Close()

	// Initialize the Bubble Tea program
	p := tea.NewProgram(
		model,
		tea.WithAltScreen(),
	)

	// Run the program
	if _, err := p.Run(); err != nil {
		log.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}
}

func runQuickConnect() {
	// Load SSH config directly
	sshConfigManager, err := config.NewSSHConfigManager()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading SSH config: %v\n", err)
		os.Exit(1)
	}

	if err := sshConfigManager.Load(); err != nil {
		fmt.Fprintf(os.Stderr, "Error loading connections: %v\n", err)
		os.Exit(1)
	}

	connections := sshConfigManager.ListConnections()
	if len(connections) == 0 {
		fmt.Println("No saved connections found.")
		os.Exit(0)
	}

	// Show connection selector
	selector := cli.NewSelector(connections)
	p := tea.NewProgram(selector)

	finalModel, err := p.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error running selector: %v\n", err)
		os.Exit(1)
	}

	// Get the selected connection
	selectorModel := finalModel.(*cli.SelectorModel)
	choice := selectorModel.Choice()

	if choice == nil {
		// User canceled
		fmt.Println("Connection canceled.")
		os.Exit(0)
	}

	// Connect with the same client as the full UI
	fmt.Printf("Connecting to %s...\n", choice.Name)
	if err := cli.ConnectDirect(*choice); err != nil {
		fmt.Fprintf(os.Stderr, "Connection failed: %v\n", err)
		os.Exit(1)
	}
}

func runInitialization() {
	sshConfigManager, err := config.NewSSHConfigManager()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing SSH config: %v\n", err)
		os.Exit(1)
	}

	if err := sshConfigManager.Load(); err != nil {
		fmt.Fprintf(os.Stderr, "Error loading SSH config: %v\n", err)
		os.Exit(1)
	}

	fmt.Println()
	fmt.Println("✓ Read local profiles. No migration performed.")
	fmt.Println()

	connections := sshConfigManager.ListConnections()
	if len(connections) > 0 {
		fmt.Printf("✓ Found %d connection(s)\n", len(connections))
	} else {
		fmt.Println("No connections found. Use 'sxt' to add connections via the full TUI.")
	}

	fmt.Println()
	fmt.Println("You can now use:")
	fmt.Println("  • sxt         - Launch full TUI")
	fmt.Println("  • sxt -l      - Quick connect mode")
	fmt.Println("  • sxt -c <id> - Direct connect by ID")
	fmt.Println("  • sxt -v 	 	 - Show version")
}

func runDirectConnect(connectionID string) {
	// Load SSH config
	sshConfigManager, err := config.NewSSHConfigManager()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading SSH config: %v\n", err)
		os.Exit(1)
	}

	if err := sshConfigManager.Load(); err != nil {
		fmt.Fprintf(os.Stderr, "Error loading connections: %v\n", err)
		os.Exit(1)
	}

	// Authentication is resolved lazily after host verification.
	var conn config.SSHConnection
	found := false
	for _, c := range sshConfigManager.ListConnections() {
		if c.ID == connectionID {
			conn, found = c, true
			break
		}
	}
	if !found {
		fmt.Fprintf(os.Stderr, "Error: Connection with ID '%s' not found.\n", connectionID)
		fmt.Fprintln(os.Stderr, "\nAvailable connections:")

		connections := sshConfigManager.ListConnections()
		if len(connections) == 0 {
			fmt.Fprintln(os.Stderr, "  (none)")
		} else {
			for _, c := range connections {
				fmt.Fprintf(os.Stderr, "  • %s (%s) - %s@%s:%d\n", c.Name, c.ID, c.Username, c.Host, c.Port)
			}
		}
		os.Exit(1)
	}

	// Connect (cli.ConnectDirect uses ssh.ConnectInteractive)
	fmt.Printf("Connecting to %s...\n", conn.Name)
	if err := cli.ConnectDirect(conn); err != nil {
		fmt.Fprintf(os.Stderr, "Connection failed: %v\n", err)
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Println("ssh-x-term - TUI to handle multiple SSH connections simultaneously")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Printf("  %s [flags] [[user@]alias]\n", os.Args[0])
	fmt.Println()
	fmt.Println("Flags:")
	fmt.Println("  -h           Show this help message")
	fmt.Println("  -F <path>    Read an alternate configuration for an alias")
	fmt.Println("  -G <alias>   Review resolved SSH settings offline")
	fmt.Println("  -ssh <alias> Connect in Go, optionally -as <user>")
	fmt.Println("  -v           Show version information")
	fmt.Println("  -i           Check local profiles without migrating SSH config")
	fmt.Println("  -l           List and select from saved SSH connections")
	fmt.Println("  -c <id>      Connect directly to a saved connection by ID")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  sxt              Start the interactive TUI")
	fmt.Println("  sxt -v           Show version")
	fmt.Println("  sxt -h           Show this help")
	fmt.Println("  sxt -i           Check local profiles (read-only)")
	fmt.Println("  sxt -l           Quick connect mode")
	fmt.Println("  sxt ops@server   Connect as ops for this session")
	fmt.Println("  sxt -c myserver  Connect to 'myserver'")
	fmt.Println()
	fmt.Println("For more information, visit: https://github.com/eugeniofciuvasile/ssh-x-term")
}

func runAlias(alias, user, file string, inspect bool) error {
	m, err := config.NewSSHConfigManager()
	if err != nil {
		return err
	}
	if file != "" {
		if _, err := os.Stat(file); err != nil {
			return err
		}
		m.ConfigPath = file
	}
	c, err := m.Resolve(alias, user)
	if err != nil {
		return err
	}
	if inspect {
		o := c.Options
		fmt.Printf("host %s\nhostname %s\nuser %s\nport %d\n", c.HostPattern, c.Host, c.Username, c.Port)
		for _, hop := range o.Jumps {
			fmt.Printf("via %s (%s@%s port %d)\n", hop.HostPattern, hop.Username, hop.Host, hop.Port)
		}
		for _, key := range o.IdentityFiles {
			fmt.Println("identityfile", key)
		}
		for _, cert := range o.CertificateFiles {
			fmt.Println("certificatefile", cert)
		}
		fmt.Printf("identitiesonly %t\npubkeyauthentication %t\npasswordauthentication %t\nbatchmode %t\n", o.IdentitiesOnly, o.PublicKeyAuth, o.PasswordAuth, o.BatchMode)
		if len(o.Preferred) > 0 {
			fmt.Println("preferredauthentications", strings.Join(o.Preferred, ","))
		}
		if o.HostKeyAlias != "" {
			fmt.Println("hostkeyalias", o.HostKeyAlias)
		}
		for _, path := range o.KnownHosts {
			fmt.Println("userknownhostsfile", path)
		}
		fmt.Printf("connecttimeout %d\nserveraliveinterval %d\nserveralivecountmax %d\n", o.ConnectTimeout, o.ServerAliveInterval, o.ServerAliveCountMax)
		for _, t := range c.Tunnels {
			fmt.Printf("tunnel %s %s:%d %s:%d\n", t.Type, t.BindHost, t.BindPort, t.TargetHost, t.TargetPort)
		}
		for _, key := range o.Ignored {
			fmt.Println("ignored", key)
		}
		if len(o.Blocked) > 0 {
			return fmt.Errorf("blocked: %s", strings.Join(o.Blocked, ", "))
		}
		return nil
	}
	return cli.ConnectDirect(c)
}
