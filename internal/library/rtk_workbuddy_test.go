package library

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"
)

// workbuddySettings is <its folder>/settings.json as read: the hooks of
// each event, and a setting of the user's beside them.
type workbuddySettings struct {
	Theme string `json:"theme"`
	Hooks map[string][]struct {
		Matcher string `json:"matcher"`
		Hooks   []struct {
			Type    string `json:"type"`
			Command string `json:"command"`
			Timeout int    `json:"timeout"`
		} `json:"hooks"`
	} `json:"hooks"`
}

// TestRTKWorkBuddy: WorkBuddy had no row on the RTK page, though its hooks
// are Claude Code's: rtk init has no WorkBuddy agent, so magpie writes the
// hook itself — the group rtk writes for Claude Code, matcher Bash (its
// shell tool) and rtk hook claude, whose hookSpecificOutput.updatedInput is
// what WorkBuddy applies. Switching it off takes that group out and nothing
// else: not the user's own hooks, not the rest of the file. Both builds are
// wired, each in its own folder.
func TestRTKWorkBuddy(t *testing.T) {
	h := sandbox(t)
	// rtk installed: the hook runs it by name, though magpie never runs it
	write(t, filepath.Join(h, "bin", "rtk"), "#!/bin/sh\n")
	write(t, filepath.Join(h, "bin", "rtk.exe"), "")

	file := func(dir string) string { return filepath.Join(h, dir, "settings.json") }
	both := []struct{ id, dir string }{{"workbuddy", ".workbuddy"}, {"workbuddy-ai", ".workbuddy-ai"}}
	for _, b := range both {
		write(t, filepath.Join(h, b.dir, "models.json"), "[]")
	}
	holdApp(t, h, "WorkBuddy.app", "com.tencent.workbuddy.mac")
	holdApp(t, h, "WorkBuddy AI.app", "com.workbuddy.workbuddy-ai")
	// the user's own hooks and settings, which a switch must leave
	for _, b := range both {
		write(t, file(b.dir), `{
  "theme": "dark",
  "hooks": {
    "PreToolUse": [
      {"matcher": "Edit", "hooks": [{"type": "command", "command": "my-lint"}]}
    ],
    "Stop": [
      {"hooks": [{"type": "command", "command": "notify"}]}
    ]
  }
}
`)
	}

	load := func(dir string) workbuddySettings {
		t.Helper()
		var d workbuddySettings
		b := read(t, file(dir))
		if err := json.Unmarshal([]byte(b), &d); err != nil {
			t.Fatalf("%s: %v\n%s", dir, err, b)
		}
		return d
	}
	row := func(id string) RTKAgent {
		t.Helper()
		for _, a := range ReadRTK().Agents {
			if a.ID == id {
				return a
			}
		}
		t.Fatalf("%s isn't on the RTK page", id)
		return RTKAgent{}
	}
	// ours is the last group of PreToolUse: Bash, rtk hook claude
	ours := func(dir string) bool {
		t.Helper()
		g := load(dir).Hooks["PreToolUse"]
		return len(g) == 2 && g[1].Matcher == "Bash" && len(g[1].Hooks) == 1 &&
			g[1].Hooks[0].Type == "command" && g[1].Hooks[0].Command == workbuddyHook && g[1].Hooks[0].Timeout == 30
	}
	// and the user's own hooks and settings are as they were
	mine := func(dir string) bool {
		t.Helper()
		d := load(dir)
		g := d.Hooks["PreToolUse"]
		return d.Theme == "dark" && len(g) > 0 && g[0].Matcher == "Edit" && g[0].Hooks[0].Command == "my-lint" &&
			len(d.Hooks["Stop"]) == 1 && d.Hooks["Stop"][0].Hooks[0].Command == "notify"
	}

	for _, b := range both {
		if a := row(b.id); a.On || a.NoHook || a.Blocked != "" {
			t.Fatalf("%s before switching on: %+v", b.id, a)
		}
		if id, err := RTKTakes(b.id); err != nil || id != b.id {
			t.Fatalf("RTKTakes(%s) = %q, %v", b.id, id, err)
		}
		v, err := SetRTK(b.id, true)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(v.Restart, []string{b.id}) || v.Backup == "" {
			t.Fatalf("%s: restart %v, backup %q", b.id, v.Restart, v.Backup)
		}
		if !ours(b.dir) || !mine(b.dir) {
			t.Fatalf("%s after switching on:\n%s", b.id, read(t, file(b.dir)))
		}
		if !row(b.id).On {
			t.Fatalf("%s isn't seen with rtk on", b.id)
		}
		// a second write adds no second group
		if err := addHook(file(b.dir), "hooks.PreToolUse", "Bash", workbuddyHook, 30); err != nil {
			t.Fatal(err)
		}
		if !ours(b.dir) {
			t.Fatalf("%s has rtk's hook twice:\n%s", b.id, read(t, file(b.dir)))
		}
		// a sync doesn't take it out
		if err := targetByID(b.id).Agent.Sync(); err != nil {
			t.Fatal(err)
		}
		if !ours(b.dir) {
			t.Fatalf("%s lost rtk's hook in a sync:\n%s", b.id, read(t, file(b.dir)))
		}
		if _, err := SetRTK(b.id, false); err != nil {
			t.Fatal(err)
		}
		if ours(b.dir) || !mine(b.dir) {
			t.Fatalf("%s after switching off:\n%s", b.id, read(t, file(b.dir)))
		}
		if row(b.id).On {
			t.Fatalf("%s is still seen with rtk on", b.id)
		}
	}
}
