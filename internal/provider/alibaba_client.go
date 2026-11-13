package provider

// A Token Plan's usage is read with a console token. Alibaba's own client
// (Bailian CLI) keeps one after `bl auth login --console`, in
// ~/.bailian/config.json, and it is the same token magpie mints from an
// account's access key (alibaba_usage.go): so a plan is read either way,
// and a user who signed in with the client needs no access key at all.
// magpie reads that file and never writes it, and never signs in itself:
// a session that has expired is the client's to renew.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// aliClientConfig is one sign-in of Alibaba's client: the region it is
// for, the console site, the token it holds and the agent it switches to.
type aliClientConfig struct {
	Region string          `json:"console_region"`
	Site   string          `json:"console_site"`
	Token  string          `json:"access_token"`
	Agent  json.RawMessage `json:"console_switch_agent"`
}

// aliClientToken is the console token Alibaba's client holds for region,
// and the switchAgent the console takes with it: ok false when the client
// holds none for that region.
func aliClientToken(region string) (token string, agent any, ok bool) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", nil, false
	}
	raw, err := os.ReadFile(filepath.Join(home, ".bailian", "config.json"))
	if err != nil {
		return "", nil, false
	}
	var all map[string]json.RawMessage
	if json.Unmarshal(raw, &all) != nil {
		return "", nil, false
	}
	// its sections are named for the config they hold ("token-plan"),
	// active_config naming the one in use; any section signed in to the
	// region will do, the token being the account's
	for _, v := range all {
		var c aliClientConfig
		if json.Unmarshal(v, &c) != nil {
			continue
		}
		c.Token = strings.TrimSpace(c.Token)
		if c.Token == "" || !strings.EqualFold(c.Region, region) {
			continue
		}
		return c.Token, aliSwitchAgent(c.Agent), true
	}
	return "", nil, false
}

// aliSwitchAgent is the console's switchAgent as the gateway takes it, or
// nil when the client holds none.
func aliSwitchAgent(raw json.RawMessage) any {
	if len(raw) == 0 {
		return nil
	}
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return nil
	}
	switch x := v.(type) {
	case string:
		if x == "" {
			return nil
		}
	case float64:
		if x == 0 {
			return nil
		}
	}
	return v
}