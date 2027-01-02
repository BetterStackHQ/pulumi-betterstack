// Package testtemp gives a test binary a temp folder of its own.
package testtemp

import (
	"fmt"
	"os"
	"os/exec"
)

// A killed run or one past `go test`'s timeout runs no cleanup, so a shell outside the test binary removes the folder:
// its input ends when the binary does, however that happens. Programs the tests started can outlive the binary for a
// moment and write the folder again, so it is removed until it stays away.
const sweep = `trap '' INT TERM HUP
cat >/dev/null
[ -e "$0" ] || exit 0
for i in 1 2 3 4 5; do chmod -R u+rwx "$0" 2>/dev/null; rm -rf "$0" 2>/dev/null; sleep 1; done`

// Run calls run, a TestMain's m.Run, with TMPDIR set to a new folder, and removes it once the test binary ends.
func Run(run func() int) int {
	folder, err := os.MkdirTemp("", "go-test-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	sweeper := exec.Command("sh", "-c", sweep, folder)
	if input, err := sweeper.StdinPipe(); err == nil && sweeper.Start() == nil {
		defer func() { _ = input.Close() }()
	}
	defer func() { _ = os.RemoveAll(folder) }()
	if err := os.Setenv("TMPDIR", folder); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return run()
}
