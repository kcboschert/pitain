package app_test

import (
	"testing"

	"github.com/kcboschert/pitain/internal/app"
)

func TestProject(t *testing.T) {
	got := app.Project("/root/Pitain")
	if got != "pitain-pitain-453621e4" { // sha256("/root/Pitain")[:8]
		t.Fatalf("got %q", got)
	}
}

func TestProjectSameBasenameDifferentDir(t *testing.T) {
	a := app.Project("/root/foo/bar")
	b := app.Project("/baz/foo/bar")
	if a == b {
		t.Fatalf("collision: %q", a)
	}
}