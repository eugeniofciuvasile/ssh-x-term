package config

import (
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// SetPersonalVault selects personal storage instead of a shared collection.
func (b *BitwardenManager) SetPersonalVault(value bool) { b.personalVault = value }

// IsPersonalVault reports the current scope.
func (b *BitwardenManager) IsPersonalVault() bool { return b.personalVault }

// GetSelectedCollection returns the active organization collection, if any.
func (b *BitwardenManager) GetSelectedCollection() *Collection { return b.selectedCollection }

// SetSelectedCollection sets the target for organization reads and writes.
func (b *BitwardenManager) SetSelectedCollection(collection *Collection) {
	b.selectedCollection = collection
}

// LoadOrganizations fetches the available organizations after a vault sync.
func (b *BitwardenManager) LoadOrganizations() error {
	if err := b.Sync(); err != nil {
		return err
	}
	out, err := b.run(nil, "list", "organizations")
	if err != nil {
		return err
	}
	var orgs []Organization
	if err := json.Unmarshal(out, &orgs); err != nil {
		return err
	}
	b.vaultMutex.Lock()
	defer b.vaultMutex.Unlock()
	if err := b.ctx.Err(); err != nil {
		return err
	}
	b.organizations = orgs
	return nil
}

// ListOrganizations returns a snapshot for the organization picker.
func (b *BitwardenManager) ListOrganizations() []Organization {
	b.vaultMutex.Lock()
	defer b.vaultMutex.Unlock()
	return slices.Clone(b.organizations)
}

// LoadCollectionsByOrganizationID refreshes collections in the selected organization.
func (b *BitwardenManager) LoadCollectionsByOrganizationID(id string) error {
	if err := b.Sync(); err != nil {
		return err
	}
	out, err := b.run(nil, "list", "collections", "--organizationid", id)
	if err != nil {
		return err
	}
	var collections []Collection
	if err := json.Unmarshal(out, &collections); err != nil {
		return err
	}
	b.vaultMutex.Lock()
	defer b.vaultMutex.Unlock()
	if err := b.ctx.Err(); err != nil {
		return err
	}
	b.collections = collections
	return nil
}

// ListCollections returns a snapshot for the collection picker.
func (b *BitwardenManager) ListCollections() []Collection {
	b.vaultMutex.Lock()
	defer b.vaultMutex.Unlock()
	return slices.Clone(b.collections)
}

// Load lists personal SSH logins without opening another CLI session.
func (b *BitwardenManager) Load() error { return b.loadItems("--organizationid", "null") }

// LoadConnectionsByCollectionID refreshes SSH logins in one shared collection.
func (b *BitwardenManager) LoadConnectionsByCollectionID(id string) error {
	if id == "" {
		return errors.New("missing collection ID")
	}
	if err := b.Sync(); err != nil {
		return err
	}
	return b.loadItems("--collectionid", id)
}

func (b *BitwardenManager) loadItems(flag, id string) error {
	out, err := b.run(nil, "list", "items", flag, id)
	if err != nil {
		return err
	}
	items, err := parseVaultItems(out)
	if err != nil {
		return err
	}
	b.vaultMutex.Lock()
	defer b.vaultMutex.Unlock()
	if err := b.ctx.Err(); err != nil {
		return err
	}
	if scope := b.cfg.scope(); scope != "" {
		for id, c := range items {
			c.vaultScope = scope
			items[id] = c
		}
	}
	b.items = items
	return b.loadPreferences()
}

type vaultLogin struct {
	Type                                          int
	ID, Name, Notes, OrganizationID, RevisionDate string
	CollectionIDs                                 []string
	Login                                         struct {
		Username, Password string
		URIs               []struct{ URI string }
	}
	Fields []struct{ Name, Value string }
}

// Only SSH login items are eligible. The first valid SSH URI wins even if a
// login also contains non-SSH URIs. A malformed endpoint never becomes port 0.
func parseVaultItems(raw []byte) (map[string]SSHConnection, error) {
	var records []vaultLogin
	if err := json.Unmarshal(raw, &records); err != nil {
		return nil, err
	}
	items := make(map[string]SSHConnection)
	for _, item := range records {
		if item.Type != 1 || item.ID == "" {
			continue
		}
		c := SSHConnection{
			fromVault:      true,
			ID:             item.ID,
			Name:           item.Name,
			PublicKey:      item.Notes,
			Username:       item.Login.Username,
			OrganizationID: item.OrganizationID,
			CollectionIDs:  item.CollectionIDs,
			Port:           22,
			vaultRevision:  item.RevisionDate,
		}
		for _, entry := range item.Login.URIs {
			u, err := url.Parse(entry.URI)
			if err != nil || u.Scheme != "ssh" || u.Hostname() == "" {
				continue
			}
			if u.Port() != "" {
				n, err := strconv.Atoi(u.Port())
				if err != nil || n < 1 || n > 65535 {
					continue
				}
				c.Port = n
			}
			c.Host = u.Hostname()
			break
		}
		if c.Host == "" {
			continue
		}
		c.UsePassword = !strings.HasPrefix(item.Login.Password, "-----BEGIN ")
		for _, field := range item.Fields {
			switch strings.ToLower(field.Name) {
			case "use_password":
				c.UsePassword = strings.EqualFold(field.Value, "true")
			case "sudo_password":
				c.SudoPassword = field.Value
			case "sxt_tunnels":
				if err := json.Unmarshal([]byte(field.Value), &c.Tunnels); err != nil {
					return nil, errors.New("invalid SXT tunnel metadata")
				}
			case "pinned":
				c.Pinned = strings.EqualFold(field.Value, "true")
			case "order":
				c.Order, _ = strconv.Atoi(field.Value)
			}
		}
		if c.UsePassword {
			c.Password = item.Login.Password
		} else {
			c.PrivateKey = []byte(item.Login.Password)
		}
		items[c.ID] = c
	}
	return items, nil
}

// GetConnection looks up one loaded vault profile, including credential material.
func (b *BitwardenManager) GetConnection(id string) (SSHConnection, bool) {
	b.vaultMutex.Lock()
	defer b.vaultMutex.Unlock()
	c, ok := b.items[id]
	return cloneConnection(c), ok
}

// ListConnections returns the current scope. Do not log or persist these records.
func (b *BitwardenManager) ListConnections() []SSHConnection {
	b.vaultMutex.Lock()
	defer b.vaultMutex.Unlock()
	result := make([]SSHConnection, 0, len(b.items))
	for _, c := range b.items {
		result = append(result, cloneConnection(c))
	}
	return result
}
