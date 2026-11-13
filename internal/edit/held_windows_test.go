package edit

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

// TestWriteAtomicHeldByAnotherProgram: WorkBuddy keeps its settings.json
// open while it runs, in a way that lets the file be written but not
// replaced — a rename over it is "Access is denied". A write must still
// reach it, in place, and leave its new text whole.
func TestWriteAtomicHeldByAnotherProgram(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(path, []byte(`{"hooks":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	// the holder reads and writes, but lets nothing be replaced
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	h, err := windows.CreateFile(p, windows.GENERIC_READ|windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatalf("holding the file: %v", err)
	}
	defer windows.CloseHandle(h)

	want := `{"hooks":{"PreToolUse":[{"matcher":"Bash"}]}}`
	if err := WriteAtomic(path, []byte(want)); err != nil {
		t.Fatalf("write of a held file: %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("file %q, want %q", got, want)
	}
	// the text after the old one's end is gone, not left behind
	if err := WriteAtomic(path, []byte("{}")); err != nil {
		t.Fatalf("shorter write of a held file: %v", err)
	}
	if got, _ := os.ReadFile(path); string(got) != "{}" {
		t.Fatalf("file %q after a shorter write", got)
	}
}
