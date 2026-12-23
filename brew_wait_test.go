package update

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// fakeBrew answers `brew info --json=v2` with the versions in turn (the last one repeats) and
// every other brew call with success. It returns how many info calls were made.
func fakeBrew(t *testing.T, versions ...string) *int {
	t.Helper()
	calls := 0
	origExec, origSleep, origMax, origPoll := execCommand, sleep, brewWaitMax, brewPollEvery
	execCommand = func(name string, args ...string) *exec.Cmd {
		if name == "brew" && len(args) > 0 && args[0] == "info" {
			v := versions[min(calls, len(versions)-1)]
			calls++
			if v == "" {
				return exec.Command("false")
			}
			return exec.Command("echo", fmt.Sprintf(`{"formulae":[{"versions":{"stable":%q}}],"casks":[]}`, v))
		}
		return exec.Command("true")
	}
	sleep = func(time.Duration) {}
	brewWaitMax, brewPollEvery = time.Second, 0
	t.Cleanup(func() { execCommand, sleep, brewWaitMax, brewPollEvery = origExec, origSleep, origMax, origPoll })
	return &calls
}

func TestWaitForTap_AlreadyThere(t *testing.T) {
	calls := fakeBrew(t, "1.5.0")
	if err := waitForTap("bluefunda/tap/bai", "1.5.0", "bai"); err != nil {
		t.Fatal(err)
	}
	if *calls != 1 {
		t.Errorf("checked %d times, want 1 (no waiting)", *calls)
	}
}

func TestWaitForTap_CatchesUp(t *testing.T) {
	calls := fakeBrew(t, "1.4.0", "1.4.0", "1.5.0")
	if err := waitForTap("bluefunda/tap/bai", "1.5.0", "bai"); err != nil {
		t.Fatal(err)
	}
	if *calls != 3 {
		t.Errorf("checked %d times, want 3", *calls)
	}
}

func TestWaitForTap_NeverCatchesUp(t *testing.T) {
	fakeBrew(t, "1.4.0")
	brewWaitMax = 5 * time.Millisecond
	sleep = func(time.Duration) { time.Sleep(time.Millisecond) }
	err := waitForTap("bluefunda/tap/bai", "1.5.0", "bai")
	if err == nil || !strings.Contains(err.Error(), "Homebrew doesn't have it yet") || !strings.Contains(err.Error(), "bai update") {
		t.Fatalf("want a friendly timeout error, got %v", err)
	}
}

func TestWaitForTap_UnreadableDoesNotBlock(t *testing.T) {
	fakeBrew(t, "")
	if err := waitForTap("bluefunda/tap/bai", "1.5.0", "bai"); err != nil {
		t.Fatalf("an unreadable tap must not block the upgrade: %v", err)
	}
}

func TestBrewTapVersion_Cask(t *testing.T) {
	origExec := execCommand
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("echo", `{"formulae":[],"casks":[{"version":"2.0.1"}]}`)
	}
	defer func() { execCommand = origExec }()
	if v := brewTapVersion("bluefunda/tap/bai"); v != "2.0.1" {
		t.Errorf("cask version = %q", v)
	}
}
