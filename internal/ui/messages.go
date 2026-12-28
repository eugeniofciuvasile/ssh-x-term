package ui

import (
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

type (
	// LoadConnectionsFinishedMsg returns the current provider's host list.
	LoadConnectionsFinishedMsg struct {
		Connections []config.SSHConnection
		Err         error
	}

	// BitwardenStatusMsg reports whether the CLI is signed in and unlocked.
	BitwardenStatusMsg struct {
		LoggedIn bool
		Unlocked bool
		Err      error
	}

	// BitwardenLoadOrganizationsMsg supplies the organizations available to the signed-in user.
	BitwardenLoadOrganizationsMsg struct {
		Organizations []config.Organization
		Err           error
	}

	// BitwardenLoadCollectionsMsg supplies collections for the selected organization.
	BitwardenLoadCollectionsMsg struct {
		Collections []config.Collection
		Err         error
	}

	// BitwardenLoadConnectionsByCollectionMsg returns SSH profiles in the selected scope.
	BitwardenLoadConnectionsByCollectionMsg struct {
		Connections []config.SSHConnection
		Err         error
	}

	// BitwardenLoginResultMsg reports the outcome of the sign-in request.
	BitwardenLoginResultMsg struct {
		Success bool
		Err     error
	}

	// BitwardenUnlockResultMsg reports whether the vault was unlocked.
	BitwardenUnlockResultMsg struct {
		Success bool
		Err     error
	}

	// SaveConnectionResultMsg reports the result of creating or editing a profile.
	SaveConnectionResultMsg struct {
		Review *config.SSHConfigEdit
		Backup string
		Err    error
	}

	// DeleteConnectionResultMsg reports the result of removing a profile.
	DeleteConnectionResultMsg struct {
		Err error
	}
)
