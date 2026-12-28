package ui

import (
	"fmt"
	"log"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
)

func (m *Model) loadPersonalVaultConnections() tea.Cmd {
	m.loading = true
	m.bitwardenManager.SetPersonalVault(true)
	m.storageBackend = m.bitwardenManager
	return m.vaultRequest(loadConnectionsCmd(m.bitwardenManager))
}

func loadConnectionsCmd(backend config.Storage) tea.Cmd {
	return func() tea.Msg {
		switch b := backend.(type) {
		case *config.SSHConfigManager:
			if err := b.Load(); err != nil {
				log.Printf("LoadConnectionsFinishedMsg: error loading SSH config manager: %v", err)
				return LoadConnectionsFinishedMsg{Err: err}
			}
			return LoadConnectionsFinishedMsg{Connections: b.ListConnections()}
		case *config.BitwardenManager:
			var err error
			if b.IsPersonalVault() {
				err = b.Load()
			} else {
				coll := b.GetSelectedCollection()
				if coll == nil {
					log.Printf("LoadConnectionsFinishedMsg: no selected collection in Bitwarden")
					return LoadConnectionsFinishedMsg{Err: fmt.Errorf("no selected collection")}
				}
				err = b.LoadConnectionsByCollectionID(coll.ID)
			}
			if err != nil {
				log.Printf("LoadConnectionsFinishedMsg: error loading bitwarden: %v", err)
				return LoadConnectionsFinishedMsg{Err: err}
			}
			return LoadConnectionsFinishedMsg{Connections: b.ListConnections()}
		default:
			log.Printf("LoadConnectionsFinishedMsg: unknown storage backend")
			return LoadConnectionsFinishedMsg{Err: fmt.Errorf("unknown storage backend")}
		}
	}
}

func loadBitwardenStatusCmd(bw *config.BitwardenManager) tea.Cmd {
	return func() tea.Msg {
		loggedIn, unlocked, err := bw.Status()
		if err != nil {
			log.Printf("BitwardenStatusMsg: error getting status: %v", err)
		}
		return BitwardenStatusMsg{
			LoggedIn: loggedIn,
			Unlocked: unlocked,
			Err:      err,
		}
	}
}

func loadBitwardenOrganizationsCmd(bw *config.BitwardenManager) tea.Cmd {
	return func() tea.Msg {
		if err := bw.LoadOrganizations(); err != nil {
			log.Printf("BitwardenLoadOrganizationsMsg: error loading organizations: %v", err)
			return BitwardenLoadOrganizationsMsg{Err: err}
		}
		return BitwardenLoadOrganizationsMsg{Organizations: bw.ListOrganizations()}
	}
}

func loadBitwardenCollectionsCmd(bw *config.BitwardenManager, orgID string) tea.Cmd {
	return func() tea.Msg {
		if err := bw.LoadCollectionsByOrganizationID(orgID); err != nil {
			log.Printf("BitwardenLoadCollectionsMsg: error loading collections: %v", err)
			return BitwardenLoadCollectionsMsg{Err: err}
		}
		return BitwardenLoadCollectionsMsg{Collections: bw.ListCollections()}
	}
}

func loadBitwardenConnectionsByCollectionCmd(
	bw *config.BitwardenManager,
	collectionID string,
) tea.Cmd {
	return func() tea.Msg {
		if err := bw.LoadConnectionsByCollectionID(collectionID); err != nil {
			log.Printf(
				"BitwardenLoadConnectionsByCollectionMsg: error loading connections: %v",
				err,
			)
			return BitwardenLoadConnectionsByCollectionMsg{Err: err}
		}
		return BitwardenLoadConnectionsByCollectionMsg{Connections: bw.ListConnections()}
	}
}

func loginBitwardenCmd(bw *config.BitwardenManager, password, otp string) tea.Cmd {
	return func() tea.Msg {
		if err := bw.Login(password, otp); err != nil {
			log.Printf("BitwardenLoginResultMsg: error logging in: %v", err)
			return BitwardenLoginResultMsg{Success: false, Err: err}
		}
		return BitwardenLoginResultMsg{Success: true}
	}
}

func unlockBitwardenCmd(bw *config.BitwardenManager, password string) tea.Cmd {
	return func() tea.Msg {
		if err := bw.Unlock(password); err != nil {
			log.Printf("BitwardenUnlockResultMsg: error unlocking: %v", err)
			return BitwardenUnlockResultMsg{Success: false, Err: err}
		}
		return BitwardenUnlockResultMsg{Success: true}
	}
}

func saveConnectionCmd(
	backend config.Storage,
	bitwardenManager *config.BitwardenManager,
	bitwardenCollectionList *components.BitwardenCollectionList,
	bitwardenOrganizationList *components.BitwardenOrganizationList,
	conn config.SSHConnection,
	isEdit bool,
) tea.Cmd {
	return func() tea.Msg {
		var err error
		if isEdit {
			if local, ok := backend.(*config.SSHConfigManager); ok && conn.Imported {
				review, err := local.ReviewSSHConfig(conn)
				if err != nil || review != nil {
					return SaveConnectionResultMsg{Review: review, Err: err}
				}
			}
			err = backend.EditConnection(conn)
		} else if bitwardenManager != nil && backend == bitwardenManager &&
			!bitwardenManager.IsPersonalVault() {
			col := bitwardenCollectionList.SelectedCollection()
			org := bitwardenOrganizationList.SelectedOrganization()
			if col == nil || org == nil {
				return SaveConnectionResultMsg{Err: fmt.Errorf("select a vault collection first")}
			}
			err = bitwardenManager.AddConnectionInCollectionAndOrganization(conn, org.ID, col.ID)
		} else {
			err = backend.AddConnection(conn)
		}
		return SaveConnectionResultMsg{Err: err}
	}
}

func deleteConnectionCmd(backend config.Storage, id string) tea.Cmd {
	return func() tea.Msg {
		err := backend.DeleteConnection(id)
		return DeleteConnectionResultMsg{Err: err}
	}
}

// A canceled vault request may still deliver a result. Match on the adapter
// instance so that it cannot switch sources or show a stale login prompt.
type vaultReply struct {
	owner *config.BitwardenManager
	msg   tea.Msg
}

func (m *Model) vaultRequest(cmd tea.Cmd) tea.Cmd {
	owner := m.bitwardenManager
	m.vaultPending = true
	m.loading = true
	return tea.Batch(func() tea.Msg { return vaultReply{owner, cmd()} }, m.spinner.Tick)
}
