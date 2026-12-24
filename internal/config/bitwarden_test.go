package config

import (
	"encoding/json"
	"testing"
)

func TestVaultSSHCodec(t *testing.T) {
	raw := []byte(`[
  {
    "id": "web",
    "type": 1,
    "login": {
      "uris": [
        {
          "uri": "https://example.invalid"
        }
      ]
    }
  },
  {
    "id": "bad",
    "type": 1,
    "login": {
      "uris": [
        {
          "uri": "ssh://test:99999"
        }
      ]
    }
  },
  {
    "id": "v6",
    "type": 1,
    "name": "Node",
    "revisionDate": "old",
    "collectionIds": [
      "group"
    ],
    "login": {
      "username": "ops",
      "password": "fixture",
      "uris": [
        {
          "uri": "https://example.invalid"
        },
        {
          "uri": "ssh://[::1]:2222"
        }
      ]
    },
    "fields": [
      {
        "name": "use_password",
        "value": "true"
      },
      {
        "name": "sudo_password",
        "value": "other"
      }
    ]
  },
  {
    "id": "key",
    "type": 1,
    "login": {
      "password": "synthetic key",
      "uris": [
        {
          "uri": "ssh://test"
        }
      ]
    },
    "fields": [
      {
        "name": "use_password",
        "value": "false"
      }
    ]
  }
]`)
	items, err := parseVaultItems(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("got %d logins", len(items))
	}
	c := items["v6"]
	if c.Host != "::1" || c.Port != 2222 || c.Username != "ops" || c.Password != "fixture" ||
		c.SudoPassword != "other" ||
		c.vaultRevision != "old" {
		t.Fatal("did not parse SSH login")
	}
	if k := items["key"]; k.Port != 22 || k.Password != "" ||
		string(k.PrivateKey) != "synthetic key" {
		t.Fatal("key was not separated from password")
	}
}

func TestVaultEditPreservesUnrelatedFields(t *testing.T) {
	var item map[string]any
	if err := json.Unmarshal(
		[]byte(
			`{
  "notes": "keep",
  "favorite": true,
  "login": {
    "totp": "unchanged",
    "uris": [
      {
        "uri": "https://example.invalid"
      },
      {
        "uri": "ssh://old",
        "match": 1
      }
    ]
  },
  "fields": [
    {
      "name": "custom",
      "value": "keep"
    }
  ]
}`,
		),
		&item,
	); err != nil {
		t.Fatal(err)
	}
	c := SSHConnection{
		ID:          "x",
		Host:        "::1",
		Port:        2222,
		UsePassword: true,
		Tunnels:     []TunnelConfig{{ID: "test", Name: "fixture"}},
	}
	if err := patchLogin(item, c); err != nil {
		t.Fatal(err)
	}
	login := item["login"].(map[string]any)
	uris := login["uris"].([]any)
	sshURI := uris[1].(map[string]any)
	if item["notes"] != "keep" || item["favorite"] != true || login["totp"] != "unchanged" ||
		len(uris) != 2 ||
		sshURI["uri"] != "ssh://[::1]:2222" ||
		sshURI["match"] != float64(1) {
		t.Fatal("non-SXT settings changed")
	}
	if item["fields"].([]any)[0].(map[string]any)["value"] != "keep" {
		t.Fatal("lost unrelated fields")
	}
	item["type"], item["id"] = 1, "x"
	data, err := json.Marshal([]any{item})
	if err != nil {
		t.Fatal(err)
	}
	items, err := parseVaultItems(data)
	if err != nil || len(items["x"].Tunnels) != 1 {
		t.Fatal("tunnel round trip", err)
	}
}
