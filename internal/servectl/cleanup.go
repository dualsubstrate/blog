package servectl

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// servePorts differ from the Behaviour Engineering site's (1313, 3848, 3849) so both can run at once.
var servePorts = []int{3858, 3859, 28492}

// Cleanup stops process-compose and frees the serve ports this repository holds.
// A listener started from another folder is left running; preflight then returns an error.
func Cleanup(root string, preflight bool, quiet bool) error {
	root, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("root: %w", err)
	}
	sock := filepath.Join(root, "tmp", "process-compose.sock")

	_ = exec.Command("process-compose", "down", "-U", "-u", sock).Run()
	_ = os.Remove(sock)

	var busy []string
	for _, port := range servePorts {
		others, err := freePort(root, port)
		if err != nil {
			return err
		}
		for _, pid := range others {
			busy = append(busy, fmt.Sprintf("port %d (process %d)", port, pid))
		}
	}

	if len(busy) > 0 {
		msg := "in use from another folder, left alone: " + strings.Join(busy, ", ")
		if preflight {
			return errors.New(msg)
		}
		fmt.Fprintln(os.Stderr, "serve: "+msg)
	}
	if !preflight && !quiet {
		fmt.Printf("serve: stopped process-compose and freed its ports %v\n", servePorts)
	}
	return nil
}

// freePort stops this repository's listeners on port and returns the ones it left alone.
func freePort(root string, port int) ([]int, error) {
	pids, err := listenersOnPort(port)
	if err != nil {
		return nil, err
	}
	var ours, others []int
	for _, pid := range pids {
		if ownsProcess(root, pid) {
			ours = append(ours, pid)
		} else {
			others = append(others, pid)
		}
	}
	if len(ours) == 0 {
		return others, nil
	}
	for _, pid := range ours {
		_ = signalPID(pid, "TERM")
	}
	time.Sleep(300 * time.Millisecond)
	pids, err = listenersOnPort(port)
	if err != nil {
		return nil, err
	}
	for _, pid := range pids {
		if slices.Contains(ours, pid) {
			_ = signalPID(pid, "KILL")
		}
	}
	return others, nil
}

func ownsProcess(root string, pid int) bool {
	id := strconv.Itoa(pid)
	command, _ := exec.Command("ps", "-ww", "-o", "command=", "-p", id).Output()
	cwd, _ := exec.Command("lsof", "-a", "-p", id, "-d", "cwd", "-Fn").Output()
	return belongsTo(root, string(command), cwdFromLsof(string(cwd)))
}

// belongsTo reports whether a process works in root or names a path inside it.
func belongsTo(root, command, cwd string) bool {
	inside := root + string(filepath.Separator)
	return cwd == root || strings.HasPrefix(cwd, inside) || strings.Contains(command, inside)
}

func cwdFromLsof(out string) string {
	for line := range strings.Lines(out) {
		if path, ok := strings.CutPrefix(strings.TrimSpace(line), "n"); ok {
			return path
		}
	}
	return ""
}

func listenersOnPort(port int) ([]int, error) {
	out, err := exec.Command("lsof", "-nP", fmt.Sprintf("-iTCP:%d", port), "-sTCP:LISTEN", "-t").Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
			return nil, nil
		}
		if _, lookErr := exec.LookPath("lsof"); lookErr != nil {
			return nil, nil
		}
		return nil, fmt.Errorf("lsof port %d: %w", port, err)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	var pids []int
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		pid, err := strconv.Atoi(line)
		if err != nil {
			continue
		}
		pids = append(pids, pid)
	}
	return pids, nil
}

func signalPID(pid int, sig string) error {
	return exec.Command("kill", "-"+sig, strconv.Itoa(pid)).Run()
}
