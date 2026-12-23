package update

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// A release shows on GitHub as soon as it is published, but its Homebrew formula is pushed by
// the release job a few minutes later, after the binaries are built. Upgrading in that window
// just reinstalls the previous version, so the Homebrew upgrader waits for the tap first.
var (
	brewWaitMax   = 8 * time.Minute
	brewPollEvery = 20 * time.Second
	sleep         = time.Sleep
)

// brewTapVersion returns the version the tap offers for name (a formula or cask, optionally
// tap-qualified like "bluefunda/tap/bai"), or "" when it can't be read.
func brewTapVersion(name string) string {
	out, err := execCommand("brew", "info", "--json=v2", name).Output()
	if err != nil {
		return ""
	}
	var info struct {
		Formulae []struct {
			Versions struct {
				Stable string `json:"stable"`
			} `json:"versions"`
		} `json:"formulae"`
		Casks []struct {
			Version string `json:"version"`
		} `json:"casks"`
	}
	if json.Unmarshal(out, &info) != nil {
		return ""
	}
	if len(info.Formulae) > 0 && info.Formulae[0].Versions.Stable != "" {
		return info.Formulae[0].Versions.Stable
	}
	if len(info.Casks) > 0 {
		return info.Casks[0].Version
	}
	return ""
}

// waitForTap blocks until the tap offers version (refreshing it with `brew update`), for at most
// brewWaitMax. An unreadable tap version doesn't block: the upgrade goes ahead as before.
func waitForTap(name, version, binary string) error {
	have := brewTapVersion(name)
	if have == "" || !newerThan(version, have) {
		return nil
	}
	fmt.Fprintf(os.Stderr,
		"v%s was just released; Homebrew gets it a few minutes after the release (it has %s now). Waiting…\n",
		version, have)
	deadline := time.Now().Add(brewWaitMax)
	for time.Now().Before(deadline) {
		sleep(brewPollEvery)
		_ = execCommand("brew", "update", "--quiet").Run()
		if have = brewTapVersion(name); have != "" && !newerThan(version, have) {
			fmt.Fprintf(os.Stderr, "Homebrew has v%s now.\n", version)
			return nil
		}
	}
	return fmt.Errorf(
		"v%s is released but Homebrew doesn't have it yet (it has %s) after waiting %s.\n"+
			"Try again in a few minutes: %s update", version, have, brewWaitMax, binary)
}
