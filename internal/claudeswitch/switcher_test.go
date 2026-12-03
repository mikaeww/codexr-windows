package claudeswitch

import (
	"os"
	"path/filepath"
	"testing"
)

func open(t *testing.T) (*Switcher, string) {
	t.Helper()
	root := t.TempDir()
	primary := filepath.Join(root, "primary")
	if err := os.MkdirAll(primary, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(primary, "settings.json"), []byte(`{"theme":"dark"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	switcher, err := Open(Options{Root: filepath.Join(root, "switcher"), PrimaryDir: primary, Claude: "claude"})
	if err != nil {
		t.Fatal(err)
	}
	return switcher, root
}

func TestAddPinAndResolveSurviveReopen(t *testing.T) {
	switcher, root := open(t)
	work, err := switcher.Add("Work")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(work.ConfigDir, "settings.json")); err != nil {
		t.Fatalf("settings.json not copied: %v", err)
	}
	for _, bad := range []string{"primary", "../x", "", "a b"} {
		if _, err := switcher.Add(bad); err == nil {
			t.Fatalf("accepted invalid name %q", bad)
		}
	}
	project := filepath.Join(root, "project")
	if err := os.Mkdir(project, 0o700); err != nil {
		t.Fatal(err)
	}
	if account, err := switcher.Resolve(project, ""); err != nil || account.Name != Primary {
		t.Fatalf("unpinned directory should resolve to primary, got %v %v", account, err)
	}
	if err := switcher.Pin(project, work); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(Options{Root: switcher.root, PrimaryDir: switcher.primary, Claude: "claude"})
	if err != nil {
		t.Fatal(err)
	}
	if account, err := reopened.Resolve(project, ""); err != nil || account.Name != "Work" {
		t.Fatalf("pin lost after reopen: %v %v", account, err)
	}
	if account, err := reopened.Resolve(project, "work"); err != nil || account.Name != "Work" {
		t.Fatalf("case-insensitive lookup failed: %v %v", account, err)
	}
	if accounts, _ := reopened.Accounts(); len(accounts) != 2 || accounts[0].Name != Primary {
		t.Fatalf("unexpected accounts %v", accounts)
	}
}

func TestCorruptStateIsNotOverwritten(t *testing.T) {
	switcher, _ := open(t)
	if err := os.WriteFile(switcher.statePath(), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(Options{Root: switcher.root, PrimaryDir: switcher.primary, Claude: "claude"}); err == nil {
		t.Fatal("corrupt state.json was accepted")
	}
	data, _ := os.ReadFile(switcher.statePath())
	if string(data) != "{not json" {
		t.Fatal("corrupt state.json was replaced")
	}
}
