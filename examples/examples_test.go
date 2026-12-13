package examples_test

import (
	"context"
	"flag"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/xo/dbtpl-site/internal/dbtpl"
)

var update = flag.Bool("update", false, "write the expected output of each example from what it gives")

// bin is the dbtpl binary that TestMain builds.
var bin string

func TestMain(m *testing.M) {
	flag.Parse()
	dir, err := os.MkdirTemp("", "dbtpl-bin-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	bin, err = dbtpl.Build(context.Background(), dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

// TestEveryExampleRuns runs the commands of each example of examples/ against
// its SQLite schema, and compares what they print with expected.txt and the
// files they write with the folder models. The pages of the site show both,
// so a change of dbtpl that changes an output fails here before a reader
// sees it.
func TestEveryExampleRuns(t *testing.T) {
	dirs, err := dbtpl.Examples(".")
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) == 0 {
		t.Fatal("no example found")
	}
	for _, dir := range dirs {
		t.Run(dir, func(t *testing.T) {
			t.Parallel()
			res, err := dbtpl.Run(t.Context(), bin, dir)
			if err != nil {
				t.Fatal(err)
			}
			if *update {
				write(t, dir, res)
				return
			}
			compare(t, dir, res)
		})
	}
}

// TestTheGeneratedCodeRuns runs each program app/main.go of an example, which
// uses the Go package that dbtpl wrote for the example, and compares what it
// prints with app/expected.txt. go vet ./examples/... builds every generated
// package. This test runs the code against SQLite.
func TestTheGeneratedCodeRuns(t *testing.T) {
	apps, err := filepath.Glob(filepath.Join("*", "app", "main.go"))
	if err != nil {
		t.Fatalf("listing the programs: %v", err)
	}
	for _, app := range apps {
		dir := filepath.Dir(filepath.Dir(app))
		t.Run(dir, func(t *testing.T) {
			t.Parallel()
			cmd := exec.CommandContext(t.Context(), "go", "run", "./app")
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("running %s: %v\n%s", app, err, out)
			}
			path := filepath.Join(dir, "app", dbtpl.Expected)
			if *update {
				if err := os.WriteFile(path, out, 0o644); err != nil {
					t.Fatalf("writing %s: %v", path, err)
				}
				return
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("reading %s, run go test ./examples -update: %v", path, err)
			}
			if string(out) != string(want) {
				t.Errorf("%s printed\n%s\nwant\n%s", app, out, want)
			}
		})
	}
}

// write replaces the expected output of the example in dir with res.
func write(t *testing.T, dir string, res *dbtpl.Result) {
	t.Helper()
	out := filepath.Join(dir, dbtpl.Out)
	if err := os.RemoveAll(out); err != nil {
		t.Fatalf("removing %s: %v", out, err)
	}
	for name, buf := range res.Files {
		path := filepath.Join(out, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("making %s: %v", filepath.Dir(path), err)
		}
		if err := os.WriteFile(path, buf, 0o644); err != nil {
			t.Fatalf("writing %s: %v", path, err)
		}
	}
	path := filepath.Join(dir, dbtpl.Expected)
	if res.Output == "" {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			t.Fatalf("removing %s: %v", path, err)
		}
		return
	}
	if err := os.WriteFile(path, []byte(res.Output), 0o644); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
}

// compare reports each difference between res and the expected output of the
// example in dir.
func compare(t *testing.T, dir string, res *dbtpl.Result) {
	t.Helper()
	want, err := os.ReadFile(filepath.Join(dir, dbtpl.Expected))
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("reading %s: %v", dbtpl.Expected, err)
	}
	if res.Output != string(want) {
		t.Errorf("%s printed\n%s\nwant\n%s\nRun go test ./examples -update and read the diff", dir, res.Output, want)
	}
	files, err := dbtpl.ReadTree(filepath.Join(dir, dbtpl.Out))
	if err != nil {
		t.Fatal(err)
	}
	names := slices.Sorted(maps.Keys(files))
	for name := range maps.Keys(res.Files) {
		if _, ok := files[name]; !ok {
			names = append(names, name)
		}
	}
	for _, name := range names {
		got, ok := res.Files[name]
		switch exp, has := files[name]; {
		case !ok:
			t.Errorf("%s: dbtpl no longer writes %s/%s", dir, dbtpl.Out, name)
		case !has:
			t.Errorf("%s: dbtpl writes %s/%s, which is not expected", dir, dbtpl.Out, name)
		case string(got) != string(exp):
			t.Errorf("%s: %s/%s differs. dbtpl wrote\n%s", dir, dbtpl.Out, name, got)
		}
	}
}
