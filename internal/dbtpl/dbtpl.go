// Package dbtpl builds the dbtpl command from a source tree, runs the examples
// of the site with it, and reads the facts that the site takes from the
// documents of dbtpl. The site documents the dbtpl of one source tree, which
// DBTPL_SRC names. See D4.
package dbtpl

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	_ "modernc.org/sqlite" // creates the database of an example
)

// Error is an error of this package.
type Error string

// Error satisfies the error interface.
func (err Error) Error() string {
	return string(err)
}

// ErrNoSource is returned when neither DBTPL nor DBTPL_SRC is set.
const ErrNoSource Error = "DBTPL_SRC is not set. Set it to a checkout of github.com/xo/dbtpl, or set DBTPL to a dbtpl binary"

// Tags are the build tags of the binary. It links one driver, the pure Go
// SQLite driver, so that the build needs no C compiler.
const Tags = "no_drivers moderncsqlite"

// The files of an example. The input files are copied to the folder that the
// example runs in. Out is the folder that the example writes, and Expected
// holds what the commands print.
const (
	Script   = "run.sh"
	Schema   = "schema.sql"
	DBFile   = "app.db"
	Out      = "models"
	Expected = "expected.txt"
)

// Source returns the dbtpl source tree that DBTPL_SRC names.
func Source() (string, error) {
	src := os.Getenv("DBTPL_SRC")
	if src == "" {
		return "", ErrNoSource
	}
	abs, err := filepath.Abs(src)
	if err != nil {
		return "", fmt.Errorf("resolving DBTPL_SRC %s: %w", src, err)
	}
	if _, err := os.Stat(filepath.Join(abs, "go.mod")); err != nil {
		return "", fmt.Errorf("DBTPL_SRC %s holds no go.mod: %w", abs, err)
	}
	return abs, nil
}

// Build returns the path of a dbtpl binary. When DBTPL is set, it is the
// binary. Otherwise Build builds the source tree of DBTPL_SRC into dir.
func Build(ctx context.Context, dir string) (string, error) {
	if bin := os.Getenv("DBTPL"); bin != "" {
		abs, err := filepath.Abs(bin)
		if err != nil {
			return "", fmt.Errorf("resolving DBTPL %s: %w", bin, err)
		}
		return abs, nil
	}
	src, err := Source()
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "dbtpl")
	cmd := exec.CommandContext(ctx, "go", "build", "-tags", Tags, "-o", bin, ".")
	cmd.Dir = src
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("building dbtpl in %s: %w\n%s", src, err, out)
	}
	return bin, nil
}

// env returns the environment of a run of dbtpl. PATH holds the folder of the
// binary, the folder of the go command, which dbtpl runs to format Go code,
// and the given folders. Nothing else of the environment of the caller is
// passed, so that a run is the same on every computer.
func env(bin string, dirs ...string) ([]string, error) {
	gobin, err := exec.LookPath("go")
	if err != nil {
		return nil, fmt.Errorf("finding the go command: %w", err)
	}
	path := append([]string{filepath.Dir(bin), filepath.Dir(gobin)}, dirs...)
	out := []string{"PATH=" + strings.Join(path, string(os.PathListSeparator)), "LANG=C", "LC_ALL=C"}
	for _, name := range []string{"HOME", "TMPDIR", "GOCACHE", "GOPATH", "GOMODCACHE", "GOTOOLCHAIN"} {
		if v, ok := os.LookupEnv(name); ok {
			out = append(out, name+"="+v)
		}
	}
	return out, nil
}

// Help returns what dbtpl prints for --help of a command, such as schema.
// An empty command gives the help of dbtpl itself.
func Help(ctx context.Context, bin, command string) (string, error) {
	args := []string{"--help"}
	if command != "" {
		args = []string{command, "--help"}
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	// The help of --createdb-fmt names the sql-formatter of PATH, so PATH
	// holds nothing that a computer can add.
	cmd.Env = []string{"PATH=" + filepath.Dir(bin), "LANG=C", "LC_ALL=C"}
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("running dbtpl %s --help: %w", command, err)
	}
	return strings.TrimRight(string(out), "\n"), nil
}

// Result is what an example gives: what its commands print, and the files
// that they write in Out, by their path in Out.
type Result struct {
	Output string
	Files  map[string][]byte
}

// Run runs the example of dir with the binary bin. It copies the files of the
// example to a new folder, creates the database from Schema, runs Script with
// bash, and reads what the script wrote in Out. The script makes Out, as a
// reader does, because dbtpl writes only to a folder that exists.
func Run(ctx context.Context, bin, dir string) (*Result, error) {
	work, err := os.MkdirTemp("", "dbtpl-example-")
	if err != nil {
		return nil, fmt.Errorf("making a folder for %s: %w", dir, err)
	}
	defer os.RemoveAll(work)
	if err := copyInputs(dir, work); err != nil {
		return nil, err
	}
	if err := createDatabase(ctx, filepath.Join(work, Schema), filepath.Join(work, DBFile)); err != nil {
		return nil, fmt.Errorf("%s: %w", dir, err)
	}
	e, err := env(bin, "/usr/bin", "/bin")
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, "bash", "-eu", "-o", "pipefail", Script)
	cmd.Dir = work
	cmd.Env = e
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("running %s: %w\n%s", filepath.Join(dir, Script), err, out)
	}
	files, err := ReadTree(filepath.Join(work, Out))
	if err != nil {
		return nil, err
	}
	return &Result{Output: string(out), Files: files}, nil
}

// isInput says whether a file of an example folder is an input, which Run
// copies, rather than an expected output.
func isInput(rel string) bool {
	first, _, _ := strings.Cut(filepath.ToSlash(rel), "/")
	return first != Out && first != Expected
}

// copyInputs copies the input files of the example in dir to work.
func copyInputs(dir, work string) error {
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil || rel == "." {
			return err
		}
		if !isInput(rel) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		dst := filepath.Join(work, rel)
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		buf, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, buf, 0o644)
	})
	if err != nil {
		return fmt.Errorf("copying the example %s: %w", dir, err)
	}
	return nil
}

// createDatabase creates the SQLite database file db from the SQL in schema.
func createDatabase(ctx context.Context, schema, db string) error {
	text, err := os.ReadFile(schema)
	if err != nil {
		return fmt.Errorf("reading the schema: %w", err)
	}
	conn, err := sql.Open("sqlite", db)
	if err != nil {
		return fmt.Errorf("opening %s: %w", db, err)
	}
	if _, err := conn.ExecContext(ctx, string(text)); err != nil {
		_ = conn.Close()
		return fmt.Errorf("creating the schema: %w", err)
	}
	if err := conn.Close(); err != nil {
		return fmt.Errorf("closing %s: %w", db, err)
	}
	return nil
}

// ReadTree returns the content of every file under dir, by its slash path
// relative to dir. A missing dir holds no file.
func ReadTree(dir string) (map[string][]byte, error) {
	files := make(map[string][]byte)
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) && path == dir {
			return filepath.SkipDir
		}
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		buf, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = buf
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", dir, err)
	}
	return files, nil
}

// Examples returns the folders of the examples under root, which are the
// folders that hold a Script.
func Examples(root string) ([]string, error) {
	scripts, err := filepath.Glob(filepath.Join(root, "*", Script))
	if err != nil {
		return nil, fmt.Errorf("listing the examples: %w", err)
	}
	dirs := make([]string, 0, len(scripts))
	for _, s := range scripts {
		dirs = append(dirs, filepath.Dir(s))
	}
	slices.Sort(dirs)
	return dirs, nil
}

// Database is one row of the table of databases in docs/DATABASES.md of
// dbtpl, which go generate writes from the driver list of dbtpl.
type Database struct {
	Name    string `json:"name"`
	Scheme  string `json:"scheme"`
	Dialect string `json:"dialect"`
	Tier    string `json:"tier"`
	Insert  string `json:"insert"`
	Upsert  string `json:"upsert"`
	Driver  string `json:"driver"`
	Build   string `json:"build"`
}

// Databases reads the table of databases from docs/DATABASES.md in the dbtpl
// source tree src. It returns the rows and the table as Markdown.
func Databases(src string) ([]Database, string, error) {
	path := filepath.Join(src, "docs", "DATABASES.md")
	text, err := os.ReadFile(path)
	if err != nil {
		return nil, "", fmt.Errorf("reading the databases: %w", err)
	}
	_, rest, ok := bytes.Cut(text, []byte("<!-- DATABASES BEGIN -->\n"))
	if !ok {
		return nil, "", fmt.Errorf("%s has no DATABASES BEGIN marker", path)
	}
	table, _, ok := bytes.Cut(rest, []byte("<!-- DATABASES END -->"))
	if !ok {
		return nil, "", fmt.Errorf("%s has no DATABASES END marker", path)
	}
	var dbs []Database
	s := bufio.NewScanner(bytes.NewReader(table))
	for n := 0; s.Scan(); n++ {
		// the first two lines are the head and the rule of the table
		if n < 2 || strings.TrimSpace(s.Text()) == "" {
			continue
		}
		cells := strings.Split(strings.Trim(strings.TrimSpace(s.Text()), "|"), "|")
		if len(cells) != 8 {
			return nil, "", fmt.Errorf("%s: a row has %d cells, want 8: %s", path, len(cells), s.Text())
		}
		for i, c := range cells {
			cells[i] = strings.Trim(strings.TrimSpace(c), "`")
		}
		dbs = append(dbs, Database{
			Name: cells[0], Scheme: cells[1], Dialect: cells[2], Tier: cells[3],
			Insert: cells[4], Upsert: cells[5], Driver: cells[6], Build: cells[7],
		})
	}
	if len(dbs) == 0 {
		return nil, "", fmt.Errorf("%s: the table of databases is empty", path)
	}
	return dbs, string(table), nil
}

// Section returns the body of the section of a Markdown document of the dbtpl
// source tree src under the heading "## heading", up to the next heading of
// the same or a higher level.
func Section(src, doc, heading string) (string, error) {
	text, err := os.ReadFile(filepath.Join(src, filepath.FromSlash(doc)))
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", doc, err)
	}
	var body []string
	in := false
	for line := range strings.SplitSeq(string(text), "\n") {
		switch {
		case line == "## "+heading:
			in = true
		case in && (strings.HasPrefix(line, "## ") || strings.HasPrefix(line, "# ")):
			in = false
		case in:
			body = append(body, line)
		}
	}
	out := strings.TrimSpace(strings.Join(body, "\n"))
	if out == "" {
		return "", fmt.Errorf("%s has no section %q", doc, heading)
	}
	// A link to another document of dbtpl is relative to the document, and
	// the site has no such page, so it becomes a link to GitHub.
	base := "https://github.com/xo/dbtpl/blob/main/" + filepath.ToSlash(filepath.Dir(doc)) + "/"
	return relLink.ReplaceAllString(out, "]("+base+"${1})"), nil
}

// relLink finds a relative link of Markdown, one with no scheme and no
// leading slash or hash.
var relLink = regexp.MustCompile(`\]\(([^)/#:][^):]*)\)`)
