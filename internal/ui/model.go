package ui

import (
	"context"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// AppState represents the active screen or modal view in the application.
type AppState int

// Workspace states identify the screen that owns input and asynchronous replies.
const (
	StateConnectionList AppState = iota
	StateBitwardenConfig
	StateAddConnection
	StateEditConnection
	StateSSHTerminal
	StateSCPFileManager
	StateBitwardenLogin
	StateBitwardenUnlock
	StateOrganizationSelect
	StateCollectionSelect

	StateTunnelManager
	StateAddTunnel
	StateEditTunnel
	StateTunnelGraph
	StateTunnelOverview
)

const (
	headerHeight  = 1 // Header line at top
	footerHeight  = 1 // Footer line at bottom
	minListHeight = 5
	defaultWidth  = 60
	defaultHeight = 20
)

// Model is the main Bubble Tea model coordinating all views, forms, and states.
type Model struct {
	inspector      *sshInspector
	connectionTest *connectionTest
	upstreamMenu   *upstreamMenu
	upstreams      *config.Upstreams
	// SystemConfigPath selects an optional shared SSH file before Init.
	SystemConfigPath    string
	credentialClipboard *credentialClipboard
	vaultClock          *vaultClock
	requireVaultUnlock  bool
	recoveryEvents      chan tunnel.RecoveryEvent
	authInbox           chan *authRequest
	pendingAuth         []*authRequest
	challenge           *challengeForm
	lifetime            context.Context
	shutdown            context.CancelFunc
	listenerPrompt      *listenerPrompt
	dashboard           *components.TunnelOverview
	proxyClients        *proxyClients
	vaultProfile        *config.BitwardenProfile
	connectAfterSetup   bool
	tags                *config.HostTags
	tagMenu             *tagMenu
	vaultPending        bool
	browserLogin        bool
	settings            config.Settings
	current             config.Settings
	preferences         *settingsMenu
	trustEditor         *profileTrust
	alerts              notifications
	pointer             pointerState
	startupVault        bool
	state               AppState
	loginPicker         *loginPicker
	localList           *components.ConnectionList
	palette             *actionMenu
	storageBackend      config.Storage
	sshConfigManager    *config.SSHConfigManager
	width               int
	height              int
	connectionList      *components.ConnectionList
	connectionForm      *components.ConnectionForm
	desk                sessions
	layouts             *layoutMenu
	queue               transferQueue
	confirmQuit         bool
	scpManager          *components.SCPManager
	tunnelManager       *components.TunnelManager
	tunnelForm          *components.TunnelForm
	tunnelGraph         *components.TunnelGraphView
	currentTunnelConn   *config.SSHConnection
	bitwardenForm       *components.BitwardenConfigForm

	bitwardenLoginForm        *components.BitwardenLoginForm
	bitwardenManager          *config.BitwardenManager
	bitwardenUnlockForm       *components.BitwardenUnlockForm
	bitwardenOrganizationList *components.BitwardenOrganizationList
	bitwardenCollectionList   *components.BitwardenCollectionList
	spinner                   spinner.Model
	loading                   bool
}

// NewModel creates and initializes the root application model.
func NewModel() *Model {
	s := spinner.New()
	s.Style = theme.Ink(theme.P.Accent)
	s.Spinner = spinner.Dot
	ctx, cancel := context.WithCancel(context.Background())
	return &Model{
		credentialClipboard: newCredentialClipboard(),
		recoveryEvents:      make(chan tunnel.RecoveryEvent, 32),
		authInbox:           make(chan *authRequest),
		lifetime:            ctx,
		shutdown:            cancel,
		settings:            config.DefaultSettings(),
		current:             config.DefaultSettings(),
		state:               StateConnectionList,
		connectionList:      components.NewConnectionList(nil),
		width:               defaultWidth,
		height:              defaultHeight,
		spinner:             s,
	}
}

// Init loads preferences and local hosts before starting the selected provider.
func (m *Model) Init() tea.Cmd {
	settings, err := config.LoadSettings()
	if err != nil {
		m.problem("Settings", err.Error())
	}
	if err := validateBindings(settings.Shortcuts); err != nil {
		settings.Shortcuts = nil
		m.problem("Shortcuts", "Using default keys. "+err.Error())
	}
	m.tags, err = config.LoadHostTags()
	if err != nil {
		m.problem("Tags", err.Error())
	}
	m.connectionList.Tags = m.tags
	m.upstreams, err = config.LoadUpstreams()
	if err != nil {
		m.problem("Upstream", err.Error())
	}
	m.connectionList.Upstreams = m.upstreams
	m.settings = settings
	applyMetrics(settings)
	m.current = appearance(settings)
	m.preview(m.current)
	m.startupVault = settings.Startup == "bitwarden"
	var enableMouse tea.Cmd
	if m.settings.Mouse {
		enableMouse = tea.EnableMouseAllMotion
	}
	scm, err := config.NewSSHConfigManager()
	if err != nil {
		m.problem("Hosts", err.Error())
		return tea.Batch(enableMouse, m.popupTimer(), m.waitForChallenge, m.waitForRecovery)
	}
	scm.SystemConfigPath = m.SystemConfigPath
	m.storageBackend, m.sshConfigManager = scm, scm
	m.loading = true
	return tea.Batch(
		loadConnectionsCmd(scm),
		m.spinner.Tick,
		enableMouse,
		m.popupTimer(),
		m.waitForChallenge,
		m.waitForRecovery,
	)
}

func (m *Model) openVault() tea.Cmd {
	profile, err := config.LoadBitwardenProfile()
	if err != nil {
		m.problem("Bitwarden", err.Error())
		return nil
	}
	bw, err := config.NewBitwardenManager(&profile.Account)
	if err != nil {
		m.problem("Bitwarden", "Could not open the vault.")
		return nil
	}
	if m.requireVaultUnlock {
		bw.RequireUnlock()
	}
	m.localList = m.connectionList
	m.bitwardenManager = bw
	m.loading = true
	return m.vaultRequest(loadBitwardenStatusCmd(bw))
}

func (m *Model) returnLocal() {
	m.vaultClock = nil
	m.state = StateConnectionList
	m.storageBackend = m.sshConfigManager
	if m.localList != nil {
		m.connectionList = m.localList
	}
	m.connectionList.SetSize(m.width, m.listHeight())
	m.localList = nil
	if m.bitwardenManager != nil {
		m.bitwardenManager.Close()
	}
	m.vaultPending = false
	m.browserLogin = false
	m.bitwardenManager = nil
	m.bitwardenForm = nil
	m.bitwardenLoginForm = nil
	m.bitwardenUnlockForm = nil
	m.bitwardenCollectionList = nil
	m.bitwardenOrganizationList = nil
}

func (m *Model) inVault() bool {
	return m.bitwardenManager != nil && m.storageBackend == m.bitwardenManager
}

func (m *Model) listHeight() int {
	// Calculate available height for lists (total - header - footer)
	usableHeight := m.height - headerHeight - footerHeight
	if usableHeight < minListHeight {
		return minListHeight
	}
	return usableHeight
}
