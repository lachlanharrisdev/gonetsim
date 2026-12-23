package docs

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestSkillReferencesInSync(t *testing.T) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		want, err := fs.ReadFile(fsys, e.Name())
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join("..", "skills", "gonetsim", "references", e.Name())
		got, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("%s: missing from the skill (run `make references`): %v", e.Name(), err)
			continue
		}
		if string(got) != string(want) {
			t.Errorf("%s: skill copy is out of date (run `make references`)", e.Name())
		}
	}
}
