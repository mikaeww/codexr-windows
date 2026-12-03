// Package claudeswitch keeps several Claude Code sign-ins apart and launches
// the real `claude` CLI under the one a project is pinned to. Isolation is
// one CLAUDE_CONFIG_DIR per account; it does not touch quotas or the Claude
// desktop app.
package claudeswitch

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/mikaeww/codexr-windows/internal/launch"
	"github.com/mikaeww/codexr-windows/internal/state"
)

// Primary is the account that already lives in the default Claude config directory.
const Primary = "primary"

var accountName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

// Account is one isolated Claude Code sign-in.
type Account struct {
	Name      string
	ConfigDir string
}

// Status is what `claude auth status` reports for one account.
type Status struct {
	LoggedIn         bool   `json:"loggedIn"`
	Email            string `json:"email"`
	SubscriptionType string `json:"subscriptionType"`
	Error            string `json:"-"`
}

// Switcher owns the account directories and the per-project pins.
type Switcher struct {
	root     string
	primary  string
	claude   string
	projects map[string]string
}

type persisted struct {
	Projects map[string]string `json:"projects"`
}

// Options override the default locations; empty fields keep the defaults.
type Options struct {
	Root       string
	PrimaryDir string
	Claude     string
}

// Open loads the state directory, creating it on first use.
func Open(options Options) (*Switcher, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("resolve home directory: %w", err)
	}
	switcher := &Switcher{root: options.Root, primary: options.PrimaryDir, claude: options.Claude, projects: map[string]string{}}
	if switcher.root == "" {
		switcher.root = filepath.Join(home, ".claude-switcher")
	}
	// Deliberately not CLAUDE_CONFIG_DIR: inside a routed session that already
	// points at a secondary account, and inheriting it would make that account
	// the primary one.
	if switcher.primary == "" {
		switcher.primary = filepath.Join(home, ".claude")
	}
	if switcher.claude == "" {
		if switcher.claude, err = findClaude(); err != nil {
			return nil, err
		}
	}
	if err := os.MkdirAll(filepath.Join(switcher.root, "accounts"), 0o700); err != nil {
		return nil, fmt.Errorf("create state directory: %w", err)
	}
	if err := state.SecureDirectory(switcher.root); err != nil {
		return nil, fmt.Errorf("protect state directory: %w", err)
	}
	return switcher, switcher.load()
}

func findClaude() (string, error) {
	found, err := exec.LookPath("claude")
	if err != nil {
		return "", errors.New("no claude binary found; install Claude Code or set CLAUDE_SWITCHER_REAL_CLAUDE")
	}
	return found, nil
}

func (s *Switcher) statePath() string { return filepath.Join(s.root, "state.json") }

func (s *Switcher) load() error {
	data, err := os.ReadFile(s.statePath())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read %s: %w", s.statePath(), err)
	}
	var stored persisted
	// A corrupt file must stop here: saving over it would silently drop every pin.
	if err := json.Unmarshal(data, &stored); err != nil {
		return fmt.Errorf("parse %s: %w (fix or remove the file)", s.statePath(), err)
	}
	if stored.Projects != nil {
		s.projects = stored.Projects
	}
	return nil
}

func (s *Switcher) save() error {
	data, err := json.MarshalIndent(persisted{Projects: s.projects}, "", "  ")
	if err != nil {
		return err
	}
	temporary := s.statePath() + ".tmp"
	if err := os.WriteFile(temporary, data, 0o600); err != nil {
		return fmt.Errorf("write state: %w", err)
	}
	return os.Rename(temporary, s.statePath())
}

// Accounts lists the primary account followed by every isolated one, sorted by name.
func (s *Switcher) Accounts() ([]Account, error) {
	entries, err := os.ReadDir(filepath.Join(s.root, "accounts"))
	if err != nil {
		return nil, fmt.Errorf("list accounts: %w", err)
	}
	accounts := []Account{{Name: Primary, ConfigDir: s.primary}}
	for _, entry := range entries {
		if entry.IsDir() {
			accounts = append(accounts, Account{Name: entry.Name(), ConfigDir: filepath.Join(s.root, "accounts", entry.Name())})
		}
	}
	sort.Slice(accounts[1:], func(i, j int) bool { return accounts[i+1].Name < accounts[j+1].Name })
	return accounts, nil
}

// Account resolves a name; the match is case-insensitive because Windows users type it that way.
func (s *Switcher) Account(name string) (Account, error) {
	accounts, err := s.Accounts()
	if err != nil {
		return Account{}, err
	}
	for _, account := range accounts {
		if strings.EqualFold(account.Name, strings.TrimSpace(name)) {
			return account, nil
		}
	}
	return Account{}, fmt.Errorf("no account named %q; see `claude-switcher list`", name)
}

// Add creates an empty isolated account. The primary settings.json is copied so
// the new sign-in starts with the same theme and permissions; credentials never move.
func (s *Switcher) Add(name string) (Account, error) {
	if !accountName.MatchString(name) || strings.EqualFold(name, Primary) {
		return Account{}, fmt.Errorf("account name %q must be letters, digits, '.', '_' or '-' and not %q", name, Primary)
	}
	if _, err := s.Account(name); err == nil {
		return Account{}, fmt.Errorf("account %q already exists", name)
	}
	account := Account{Name: name, ConfigDir: filepath.Join(s.root, "accounts", name)}
	if err := os.Mkdir(account.ConfigDir, 0o700); err != nil {
		return Account{}, fmt.Errorf("create account directory: %w", err)
	}
	if err := state.SecureDirectory(account.ConfigDir); err != nil {
		return Account{}, fmt.Errorf("protect account directory: %w", err)
	}
	if err := copyFile(filepath.Join(s.primary, "settings.json"), filepath.Join(account.ConfigDir, "settings.json")); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Account{}, fmt.Errorf("copy settings.json: %w", err)
	}
	return account, nil
}

func copyFile(source, destination string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// Pin assigns a directory to an account for future launches.
func (s *Switcher) Pin(directory string, account Account) error {
	key, err := state.ProjectKey(directory)
	if err != nil {
		return err
	}
	s.projects[key] = account.Name
	return s.save()
}

// Pinned reports the account a directory is assigned to, if any.
func (s *Switcher) Pinned(directory string) (Account, bool) {
	key, err := state.ProjectKey(directory)
	if err != nil {
		return Account{}, false
	}
	name, ok := s.projects[key]
	if !ok {
		return Account{}, false
	}
	account, err := s.Account(name)
	return account, err == nil
}

// Resolve picks the account for a launch: forced name, then the directory's pin, then primary.
func (s *Switcher) Resolve(directory, forced string) (Account, error) {
	if forced != "" {
		return s.Account(forced)
	}
	if account, ok := s.Pinned(directory); ok {
		return account, nil
	}
	return s.Account(Primary)
}

// Status asks the real CLI, which is the only source that knows whether stored credentials still work.
func (s *Switcher) Status(account Account) Status {
	command := exec.Command(s.claude, "auth", "status", "--json")
	command.Env = s.environment(account)
	output, runErr := command.Output()
	var status Status
	// `claude auth status` exits 1 when signed out but still prints the JSON.
	if err := json.Unmarshal(output, &status); err != nil {
		status.Error = fmt.Sprintf("claude auth status failed: %v", errors.Join(runErr, err))
	}
	return status
}

// Login runs the interactive sign-in for one account.
func (s *Switcher) Login(account Account) error {
	return launch.Run(s.claude, []string{"auth", "login"}, s.environment(account))
}

// Launch starts the real CLI on the account with the given arguments.
func (s *Switcher) Launch(account Account, args []string) error {
	return launch.Run(s.claude, args, s.environment(account))
}

// Claude is the resolved path of the real CLI.
func (s *Switcher) Claude() string { return s.claude }

func (s *Switcher) environment(account Account) []string {
	return launch.Environment(map[string]string{"CLAUDE_CONFIG_DIR": account.ConfigDir})
}
