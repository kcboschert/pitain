package naming_test

import (
	"testing"

	"github.com/kcboschert/pitain/internal/naming"
)

func TestProject(t *testing.T) {
	got := naming.Project("/root/Pitain")
	if got != "pitain-pitain-453621e4" { // sha256("/root/Pitain")[:8]
		t.Fatalf("got %q", got)
	}
}

func TestProjectSameBasenameDifferentDir(t *testing.T) {
	a := naming.Project("/root/foo/bar")
	b := naming.Project("/baz/foo/bar")
	if a == b {
		t.Fatalf("collision: %q", a)
	}
}