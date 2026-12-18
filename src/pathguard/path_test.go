package pathguard

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRelative(t *testing.T) {
	for _, name := range []string{"../sage2.id", "../../sage-other/secret", "a/../secret", "/absolute", `..\secret`, "C:/secret", "a//b", ".. /secret", "nested/.. ./secret", "name.", "name ", ""} {
		if err := Relative(name); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
	for _, name := range []string{".", "notes.txt", "nested/notes.txt"} {
		if err := Relative(name); err != nil {
			t.Errorf("rejected %q: %v", name, err)
		}
	}
}

func TestComponent(t *testing.T) {
	for _, name := range []string{"", ".", "..", "../outside", "nested/name", "a,b", `a\b`, "C:"} {
		if err := Component(name); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
	for _, name := range []string{"chrome", "chromium", "edge", "extension-id"} {
		if err := Component(name); err != nil {
			t.Errorf("rejected %q: %v", name, err)
		}
	}
}

func TestJoinRejectsSymlinks(t *testing.T) {
	base, outside := t.TempDir(), t.TempDir()
	if err := os.Symlink(outside, filepath.Join(base, "link")); err != nil {
		t.Skip(err)
	}
	for _, name := range []string{"link", "link/new/file"} {
		if _, err := Join(base, name); err == nil {
			t.Errorf("accepted symlink path %q", name)
		}
	}
	got, err := Join(base, "new/nested/file")
	if err != nil || got != filepath.Join(base, "new", "nested", "file") {
		t.Fatalf("Join = %q, %v", got, err)
	}
}
