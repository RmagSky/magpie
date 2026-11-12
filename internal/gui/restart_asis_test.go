package gui

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/yetone/magpie/internal/update"
)

// The tray's Restart magpie starts this magpie again as it is: nothing
// downloaded, the window back if it was up and the tray alone if not, and
// the restart the user asked for coming to the front rather than quietly.
func TestRestartAsIsRelaunchesAsItWas(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	exe := filepath.Join(t.TempDir(), "magpie.exe")
	if err := os.WriteFile(exe, []byte("magpie"), 0o755); err != nil {
		t.Fatal(err)
	}
	self, _ := os.Stat(exe)

	o := updates
	updates = &updater{exe: exe, self: self}
	defer func() { updates = o }()
	wasRelaunch := relaunchBinary
	defer func() { relaunchBinary = wasRelaunch }()

	for _, window := range []bool{true, false} {
		var gotExe string
		var gotWindow bool
		relaunchBinary = func(x, old string, w bool, view string) error {
			gotExe, gotWindow = x, w
			return nil
		}
		if !restartAsIs(window, "", false) {
			t.Fatalf("window %v: restart failed", window)
		}
		if gotExe != exe || gotWindow != window {
			t.Fatalf("window %v: relaunched %q with window %v", window, gotExe, gotWindow)
		}
		if quiet, _ := takeQuietRestart(); quiet {
			t.Fatalf("window %v: a restart the user asked for is marked quiet", window)
		}
	}
}

// A binary magpie may not replace — a package manager's, one in a folder it
// can't write — is started again from the path this one started as.
func TestRestartAsIsStartsItsOwnPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	exe := filepath.Join(t.TempDir(), "magpie")
	if err := os.WriteFile(exe, []byte("magpie"), 0o755); err != nil {
		t.Fatal(err)
	}

	o, oExe := updates, startExe
	updates, startExe = &updater{}, exe // no exe: this one can't be replaced
	defer func() { updates, startExe = o, oExe }()
	wasRelaunch := relaunchBinary
	defer func() { relaunchBinary = wasRelaunch }()
	relaunchBinary = func(x, old string, window bool, view string) error {
		if x != exe {
			t.Fatalf("relaunched %q, want %q", x, exe)
		}
		return nil
	}
	if !restartAsIs(false, "", false) {
		t.Fatal("restart failed")
	}
}

// A restart that couldn't start the new magpie says so and stays: the tray
// keeps its Quit, and the click doesn't close the window it was asked from.
func TestRestartAsIsKeepsRunningWhenTheNewOneWontStart(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	exe := filepath.Join(t.TempDir(), "magpie.exe")
	if err := os.WriteFile(exe, []byte("magpie"), 0o755); err != nil {
		t.Fatal(err)
	}
	self, _ := os.Stat(exe)

	o := updates
	updates = &updater{exe: exe, self: self}
	defer func() { updates = o }()
	wasRelaunch := relaunchBinary
	defer func() { relaunchBinary = wasRelaunch }()
	relaunchBinary = func(x, old string, window bool, view string) error {
		return &update.BlockedError{Err: errors.New("this computer won't run it")}
	}
	if restartAsIs(false, "", false) {
		t.Fatal("a restart that never started says it did")
	}
	if quiet, _ := takeQuietRestart(); quiet {
		t.Fatal("a restart that never started left its mark")
	}
}
