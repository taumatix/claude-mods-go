package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// A mod that cannot describe itself prints why on stderr; build passes it on.
func TestBuildSaysWhyAModIsInvalid(t *testing.T) {
	err := build([]string{"-o", filepath.Join(t.TempDir(), "plugin"), "./testdata/nohooks"})
	if err == nil {
		t.Fatal("a mod with no hooks built")
	}
	if !strings.Contains(err.Error(), "hook") {
		t.Fatalf("the reason is missing: %v", err)
	}
}
