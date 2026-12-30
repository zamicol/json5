package json5

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestJstestModule runs the nested jstest module. Nested modules are invisible
// to `go test ./...` in the parent, so this keeps the usual root test command
// from passing without the otto/JS comparison tests. Those files are omitted
// from published module zips; skip when the nested module is absent.
func TestJstestModule(t *testing.T) {
	if _, err := os.Stat(filepath.Join("jstest", "go.mod")); err != nil {
		if os.IsNotExist(err) {
			t.Skip("jstest module is not present")
		}
		t.Fatal(err)
	}

	// Read nested-module and fixture files so the root test cache invalidates
	// when those inputs change. A nested `go test` would otherwise be invisible
	// to the cache.
	for _, root := range []string{"jstest", "testdata"} {
		err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() {
				return nil
			}
			_, err = os.ReadFile(path)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	cmd := exec.Command("go", "test", "-count=1", "./...")
	cmd.Dir = "jstest"
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("jstest module tests failed: %v\n%s", err, out)
	}
}
