package config

import (
	"encoding/json"
	"errors"
	"net"
	"os"
	"strconv"
	"strings"
)

// Save satisfies Storage. Individual vault mutations are committed immediately.
func (b *BitwardenManager) Save() error { return nil }

// DeleteConnection moves an item to the vault trash. The UI reloads its scope.
func (b *BitwardenManager) DeleteConnection(id string) error {
	if id == "" {
		return errors.New("missing vault item ID")
	}
	c, _ := b.GetConnection(id)
	if _, err := b.run(nil, "delete", "item", id); err != nil {
		return err
	}
	var cleanup error
	for _, rule := range c.Tunnels {
		cleanup = errors.Join(cleanup, c.removeProxyPassword(rule))
	}
	return cleanup
}

// AddConnection creates a personal SSH login.
func (b *BitwardenManager) AddConnection(c SSHConnection) error {
	return b.AddConnectionInCollectionAndOrganization(c, "", "")
}

// AddConnectionInCollectionAndOrganization creates an SSH login with explicit ownership.
func (b *BitwardenManager) AddConnectionInCollectionAndOrganization(
	c SSHConnection,
	org, collection string,
) error {
	if (org == "") != (collection == "") {
		return errors.New("incomplete vault scope")
	}
	item := map[string]any{"type": 1}
	if org != "" {
		item["organizationId"] = org
		item["collectionIds"] = []string{collection}
	}
	if err := patchLogin(item, c); err != nil {
		return err
	}
	return b.writeItem(item, "create", "item")
}

// EditConnection merges SXT fields into the current item before the CLI's
// whole-item replacement. Reject changes made since the listing was loaded.
func (b *BitwardenManager) EditConnection(c SSHConnection) error {
	if c.ID == "" {
		return errors.New("missing vault item ID")
	}
	raw, err := b.run(nil, "get", "item", c.ID)
	if err != nil {
		return err
	}
	var item map[string]any
	if err := json.Unmarshal(raw, &item); err != nil {
		return err
	}
	if item["id"] != c.ID || item["type"] != float64(1) {
		return errors.New("unexpected vault item")
	}
	if c.vaultRevision != "" && item["revisionDate"] != c.vaultRevision {
		return errors.New("vault item changed since loading")
	}
	if err := patchLogin(item, c); err != nil {
		return err
	}
	if err := b.writeItem(item, "edit", "item", c.ID); err != nil {
		return err
	}
	// The next edit needs the revision that the server just assigned.
	if b.selectedCollection != nil && !b.personalVault {
		return b.loadItems("--collectionid", b.selectedCollection.ID)
	}
	return b.Load()
}

func (b *BitwardenManager) writeItem(item map[string]any, args ...string) error {
	raw, err := json.Marshal(item)
	if err != nil {
		return err
	}
	encoded, err := b.runBW(raw, nil, "encode")
	if err != nil {
		return err
	}
	_, err = b.run(encoded, args...)
	return err
}

func patchLogin(item map[string]any, c SSHConnection) error {
	value := c.Password
	if !c.UsePassword {
		switch {
		case len(c.PrivateKey) > 0 && c.KeyFile == "":
			value = string(c.PrivateKey)
		case c.KeyFile != "":
			path := ExpandPath(c.KeyFile)
			key, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			value = string(key)
			pub, err := os.ReadFile(path + ".pub")
			if err == nil {
				c.PublicKey = string(pub)
			} else if !os.IsNotExist(err) {
				return err
			}
		default:
			return errors.New("select a private key")
		}
	}
	login, _ := item["login"].(map[string]any)
	if login == nil {
		login = make(map[string]any)
	}
	login["username"], login["password"] = c.Username, value
	uri := "ssh://" + net.JoinHostPort(strings.Trim(c.Host, "[]"), strconv.Itoa(c.Port))
	uris, _ := login["uris"].([]any)
	found := false
	for _, entry := range uris {
		fields, _ := entry.(map[string]any)
		v, _ := fields["uri"].(string)
		if strings.HasPrefix(strings.ToLower(v), "ssh://") {
			fields["uri"] = uri
			found = true
			break
		}
	}
	if !found {
		uris = append(uris, map[string]any{"uri": uri})
	}
	login["uris"] = uris
	item["name"], item["login"] = c.Name, login
	if c.PublicKey != "" && item["notes"] == nil {
		item["notes"] = c.PublicKey
	}
	fields, _ := item["fields"].([]any)
	set := func(name, value string, kind int) {
		for _, entry := range fields {
			field, _ := entry.(map[string]any)
			key, _ := field["name"].(string)
			if strings.EqualFold(key, name) {
				field["value"] = value
				field["type"] = kind
				return
			}
		}
		fields = append(fields, map[string]any{"name": name, "value": value, "type": kind})
	}
	set("use_password", strconv.FormatBool(c.UsePassword), 0)
	set("sudo_password", c.SudoPassword, 1)
	if c.Tunnels != nil {
		data, err := json.Marshal(c.Tunnels)
		if err != nil {
			return err
		}
		set("sxt_tunnels", string(data), 1)
	}
	item["fields"] = fields
	return nil
}
