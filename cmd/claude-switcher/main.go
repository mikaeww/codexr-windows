// Command claude-switcher runs Claude Code under one of several isolated
// sign-ins. All logic lives in internal/claudeswitch; this file only parses
// arguments and prints.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"

	"github.com/mikaeww/codexr-windows/internal/claudeswitch"
)

var version = "0.2.0-windows"

func main() {
	if err := run(os.Args[1:]); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			os.Exit(exit.ExitCode())
		}
		fmt.Fprintf(os.Stderr, "claude-switcher: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	switch command := first(args); command {
	case "version", "--version", "-v":
		fmt.Println(version)
		return nil
	case "help", "--help", "-h":
		usage()
		return nil
	}
	switcher, err := claudeswitch.Open(claudeswitch.Options{
		Root:       os.Getenv("CLAUDE_SWITCHER_HOME"),
		PrimaryDir: os.Getenv("CLAUDE_SWITCHER_PRIMARY"),
		Claude:     os.Getenv("CLAUDE_SWITCHER_REAL_CLAUDE"),
	})
	if err != nil {
		return err
	}
	switch command, rest := first(args), tail(args); command {
	case "":
		return commandMenu(switcher)
	case "list", "ls", "accounts":
		return commandList(switcher)
	case "add":
		return commandAdd(switcher, rest)
	case "login":
		return commandLogin(switcher, rest)
	case "use":
		return commandUse(switcher, rest)
	case "run":
		return commandRun(switcher, rest)
	default:
		usage()
		return fmt.Errorf("unknown command %q", command)
	}
}

func first(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return args[0]
}

func tail(args []string) []string {
	if len(args) == 0 {
		return nil
	}
	return args[1:]
}

func usage() {
	os.Stderr.WriteString(`claude-switcher — run Claude Code under one of several sign-ins

Usage:
  claude-switcher                  Pick an account and start Claude Code here
  claude-switcher list             Show every account and who is signed in
  claude-switcher add <name>       Create an isolated account and sign in
  claude-switcher login <name>     Sign in again on an existing account
  claude-switcher use <name>       Pin the current directory to an account
  claude-switcher run [--account <name>] [-- claude args...]
                                   Start Claude Code on the pinned account

"primary" is the account in %USERPROFILE%\.claude. Isolated accounts live in
%USERPROFILE%\.claude-switcher\accounts\<name>; delete a folder to remove one.

Environment:
  CLAUDE_SWITCHER_HOME          state directory (default ~/.claude-switcher)
  CLAUDE_SWITCHER_PRIMARY       primary config directory (default ~/.claude)
  CLAUDE_SWITCHER_REAL_CLAUDE   path to the real claude executable
`)
}

func commandList(switcher *claudeswitch.Switcher) error {
	accounts, err := switcher.Accounts()
	if err != nil {
		return err
	}
	working, _ := os.Getwd()
	current, _ := switcher.Resolve(working, "")
	for index, line := range describe(switcher, accounts) {
		marker := " "
		if accounts[index].Name == current.Name {
			marker = "*"
		}
		fmt.Printf("%s %d  %s\n", marker, index+1, line)
	}
	return nil
}

func describe(switcher *claudeswitch.Switcher, accounts []claudeswitch.Account) []string {
	lines := make([]string, len(accounts))
	var wait sync.WaitGroup
	for index, account := range accounts {
		wait.Add(1)
		go func() {
			defer wait.Done()
			status := switcher.Status(account)
			detail := "not signed in"
			switch {
			case status.Error != "":
				detail = status.Error
			case status.LoggedIn:
				detail = status.Email
				if status.SubscriptionType != "" {
					detail += " (" + status.SubscriptionType + ")"
				}
			}
			lines[index] = fmt.Sprintf("%-16s %s", account.Name, detail)
		}()
	}
	wait.Wait()
	return lines
}

func commandMenu(switcher *claudeswitch.Switcher) error {
	if err := commandList(switcher); err != nil {
		return err
	}
	working, err := os.Getwd()
	if err != nil {
		return err
	}
	current, err := switcher.Resolve(working, "")
	if err != nil {
		return err
	}
	fmt.Printf("\nStart Claude Code in %s with [1-n, Enter = %s, a = add account]: ", working, current.Name)
	answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	answer = strings.TrimSpace(answer)
	if answer == "a" {
		fmt.Print("Account name: ")
		name, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		return commandAdd(switcher, []string{strings.TrimSpace(name)})
	}
	if answer != "" {
		accounts, err := switcher.Accounts()
		if err != nil {
			return err
		}
		index, err := strconv.Atoi(answer)
		if err != nil || index < 1 || index > len(accounts) {
			return fmt.Errorf("%q is not an account number", answer)
		}
		current = accounts[index-1]
	}
	if err := switcher.Pin(working, current); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "claude-switcher: %s\n", current.Name)
	return switcher.Launch(current, nil)
}

func commandAdd(switcher *claudeswitch.Switcher, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: claude-switcher add <name>")
	}
	account, err := switcher.Add(args[0])
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "claude-switcher: created %s in %s, signing in…\n", account.Name, account.ConfigDir)
	return switcher.Login(account)
}

func commandLogin(switcher *claudeswitch.Switcher, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: claude-switcher login <name>")
	}
	account, err := switcher.Account(args[0])
	if err != nil {
		return err
	}
	return switcher.Login(account)
}

func commandUse(switcher *claudeswitch.Switcher, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: claude-switcher use <name>")
	}
	account, err := switcher.Account(args[0])
	if err != nil {
		return err
	}
	working, err := os.Getwd()
	if err != nil {
		return err
	}
	if err := switcher.Pin(working, account); err != nil {
		return err
	}
	fmt.Printf("%s → %s\n", working, account.Name)
	return nil
}

func commandRun(switcher *claudeswitch.Switcher, args []string) error {
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	forced := flags.String("account", "", "account name to use for this launch")
	dryRun := flags.Bool("dry-run", false, "print the resolved command without running it")
	if err := flags.Parse(args); err != nil {
		return err
	}
	working, err := os.Getwd()
	if err != nil {
		return err
	}
	account, err := switcher.Resolve(working, *forced)
	if err != nil {
		return err
	}
	if *forced != "" {
		if err := switcher.Pin(working, account); err != nil {
			return err
		}
	}
	if *dryRun {
		fmt.Printf("CLAUDE_CONFIG_DIR=%s\n%s %s\n", account.ConfigDir, switcher.Claude(), strings.Join(flags.Args(), " "))
		return nil
	}
	fmt.Fprintf(os.Stderr, "claude-switcher: %s\n", account.Name)
	return switcher.Launch(account, flags.Args())
}
