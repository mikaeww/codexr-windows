// Package launch hands the terminal to a real CLI (codex or claude) under an
// account-specific environment. It is shared by every launcher binary so the
// Windows environment quirks are handled in exactly one place.
package launch

import (
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
)

// Run executes the CLI with the inherited terminal. Ctrl+C is left to the
// child: the console delivers it to both processes, and a launcher that dies
// first would leave the real CLI orphaned in the same window.
func Run(executable string, args, environment []string) error {
	signal.Ignore(os.Interrupt)
	command := exec.Command(executable, args...)
	command.Env = environment
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	return command.Run()
}

// Environment copies the current environment with the given variables replaced.
// Windows treats variable names case-insensitively, so a lower-case duplicate
// left behind would shadow the override in the child.
func Environment(overrides map[string]string) []string {
	environment := make([]string, 0, len(os.Environ())+len(overrides))
	for _, entry := range os.Environ() {
		name, _, found := strings.Cut(entry, "=")
		if found {
			if runtime.GOOS == "windows" {
				name = strings.ToUpper(name)
			}
			if _, replaced := overrides[name]; replaced {
				continue
			}
		}
		environment = append(environment, entry)
	}
	for name, value := range overrides {
		environment = append(environment, name+"="+value)
	}
	return environment
}
