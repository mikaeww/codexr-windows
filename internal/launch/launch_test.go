package launch

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestEnvironmentReplacesInsteadOfDuplicating(t *testing.T) {
	t.Setenv("LAUNCH_TEST_HOME", "old")
	environment := Environment(map[string]string{"LAUNCH_TEST_HOME": "new"})
	seen := 0
	for _, entry := range environment {
		if strings.HasPrefix(entry, "LAUNCH_TEST_HOME=") {
			seen++
			if entry != "LAUNCH_TEST_HOME=new" {
				t.Fatalf("override lost: %s", entry)
			}
		}
	}
	if seen != 1 {
		t.Fatalf("expected one LAUNCH_TEST_HOME entry, got %d", seen)
	}
}

func TestRunPreservesArgumentsEnvironmentAndExitCode(t *testing.T) {
	if os.Getenv("LAUNCH_PROCESS_TEST") == "1" {
		if os.Args[len(os.Args)-1] != "spaces & literal arguments" {
			os.Exit(12)
		}
		os.Exit(23)
	}
	err := Run(os.Args[0], []string{"-test.run=TestRunPreservesArgumentsEnvironmentAndExitCode", "--", "spaces & literal arguments"}, append(os.Environ(), "LAUNCH_PROCESS_TEST=1"))
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 23 {
		t.Fatalf("child exit = %v, want 23", err)
	}
}
