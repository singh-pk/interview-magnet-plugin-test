// Command imlaunch is the Codex plugin's launcher on Windows (launcher/start.exe in the public plugin).
// Codex runs a plugin's MCP server by a path inside the plugin and expands no variables, so the plugin
// cannot name the installed engine directly; on macOS and Linux a shell script (launcher/start) does
// what this does. It starts the engine the installer put in the channel's home folder with `serve`, passes
// stdio through and returns the engine's exit code. It holds no other logic. Like the Claude Code bundle, it
// knows only that default folder, not a custom IM_HOME.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// folder is the channel's home folder under the person's home: cmd/implugin writes the test channel's
// into a test export.
var folder = ".interview-magnet-test"

func main() { os.Exit(run()) }

func run() int {
	user, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Interview Magnet: cannot find your home folder:", err)
		return 1
	}
	home := filepath.Join(user, folder)
	exe := "interview-magnet"
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	engine := filepath.Join(home, "engine", "current", exe)
	if _, err := os.Stat(engine); err != nil {
		fmt.Fprintln(os.Stderr, `Interview Magnet engine not installed. Say "set up Interview Magnet" and it installs it, or see https://interview-magnet.pages.dev/install`)
		return 1
	}
	cmd := exec.Command(engine, "serve")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return exit.ExitCode()
		}
		fmt.Fprintf(os.Stderr, "Interview Magnet engine (%s) could not start: %v\n", engine, err)
		return 1
	}
	return 0
}
