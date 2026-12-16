package ui

import (
	"os/exec"
	"strconv"
	"strings"
	"testing"
)

// Version is typed by hand, so it falls behind; it must never be older than the newest tag.
func TestVersionNotBehindTags(t *testing.T) {
	out, err := exec.Command("git", "tag", "--list", "v*").Output()
	if err != nil {
		t.Skip("no git here")
	}
	num := func(v string) (n [3]int) {
		for i, p := range strings.SplitN(strings.TrimPrefix(v, "v"), ".", 3) {
			n[i], _ = strconv.Atoi(p)
		}
		return
	}
	mine := num(Version)
	for _, tag := range strings.Fields(string(out)) {
		if t2 := num(tag); t2[0] > mine[0] || t2[0] == mine[0] && (t2[1] > mine[1] || t2[1] == mine[1] && t2[2] > mine[2]) {
			t.Errorf("Version %s is older than the tag %s: bump it in ui.go", Version, tag)
		}
	}
}
