// Command sync keeps the code, the output and the facts on the pages of the
// site equal to the examples in examples/ and to the dbtpl source tree that
// DBTPL_SRC names. A page marks a place with a comment, and this command
// rewrites what lies between the comment and its closing comment.
//
//	<!-- include examples/quickstart/schema.sql -->
//	<!-- /include -->
//	<!-- include examples/quickstart/models/author.dbtpl.go#decl:AuthorByAuthorID -->
//	<!-- /include -->
//	<!-- output examples/quickstart -->
//	<!-- /output -->
//	<!-- generate databases -->
//	<!-- /generate -->
//
// include copies a file. With #decl:NAME it copies one top level declaration
// of a Go file with its doc comment, where NAME is a function, a type, or a
// method as TYPE.METHOD. output copies the expected.txt of an example, which
// the test of examples/ compares with what the example prints. generate
// writes a fact of dbtpl:
//
//	databases                  the table of docs/DATABASES.md of dbtpl
//	tested                     the databases of the tested tier
//	help [COMMAND]             what dbtpl prints for --help
//	section DOC#HEADING        a section of a document of dbtpl
//
// The command also writes public/api/databases.json from the same table.
//
// With -check the command changes nothing and fails when a file is out of
// date.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/xo/dbtpl-site/internal/dbtpl"
)

// docs is the folder of the pages.
const docs = "src/content/docs"

// catalog is the JSON file of the databases, for agents.
const catalog = "public/api/databases.json"

// marker finds a marked place: the opening comment, the old body and the
// closing comment.
var marker = regexp.MustCompile(`(?s)<!-- (include|output|generate) ([^>]*?) -->\n(.*?)<!-- /(include|output|generate) -->`)

func main() {
	check := flag.Bool("check", false, "fail when a file is out of date and change nothing")
	flag.Parse()
	if err := run(context.Background(), *check); err != nil {
		log.Fatal(err)
	}
}

// syncer renders the marked places.
type syncer struct {
	src  string
	bin  string
	dbs  []dbtpl.Database
	tbl  string
	help map[string]string
}

func run(ctx context.Context, check bool) error {
	src, err := dbtpl.Source()
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "dbtpl-sync-")
	if err != nil {
		return fmt.Errorf("making a folder for the binary: %w", err)
	}
	defer os.RemoveAll(dir)
	bin, err := dbtpl.Build(ctx, dir)
	if err != nil {
		return err
	}
	dbs, tbl, err := dbtpl.Databases(src)
	if err != nil {
		return err
	}
	s := &syncer{src: src, bin: bin, dbs: dbs, tbl: tbl, help: make(map[string]string)}
	var stale []string
	err = filepath.WalkDir(docs, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".md" {
			return err
		}
		old, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("reading %s: %w", path, err)
		}
		out, err := s.page(ctx, path, old)
		if err != nil {
			return err
		}
		return update(path, old, out, check, &stale)
	})
	if err != nil {
		return err
	}
	cat, err := json.MarshalIndent(map[string]any{
		"source":    "https://github.com/xo/dbtpl/blob/main/docs/DATABASES.md",
		"note":      "Every database that dbtpl links, with its URL scheme, dbmeta dialect, tier, insert and upsert modes, Go driver and build tag. tested means that the booktest example of dbtpl was generated, built and run against the database.",
		"databases": dbs,
	}, "", "    ")
	if err != nil {
		return fmt.Errorf("encoding %s: %w", catalog, err)
	}
	old, err := os.ReadFile(catalog)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("reading %s: %w", catalog, err)
	}
	if err := os.MkdirAll(filepath.Dir(catalog), 0o755); err != nil {
		return fmt.Errorf("making %s: %w", filepath.Dir(catalog), err)
	}
	if err := update(catalog, old, append(cat, '\n'), check, &stale); err != nil {
		return err
	}
	if check && len(stale) > 0 {
		return fmt.Errorf("out of date, run go run ./cmd/sync: %s", strings.Join(stale, ", "))
	}
	return nil
}

// update writes out to path when it differs from old, and adds path to
// stale. With check it writes nothing.
func update(path string, old, out []byte, check bool, stale *[]string) error {
	if bytes.Equal(old, out) {
		return nil
	}
	*stale = append(*stale, path)
	if check {
		return nil
	}
	if err := os.WriteFile(path, out, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	return nil
}

// page returns the page text with every marked place rendered again.
func (s *syncer) page(ctx context.Context, path string, text []byte) ([]byte, error) {
	var errs error
	out := marker.ReplaceAllFunc(text, func(m []byte) []byte {
		sub := marker.FindSubmatch(m)
		kind, arg := string(sub[1]), strings.TrimSpace(string(sub[2]))
		if kind != string(sub[4]) {
			errs = errors.Join(errs, fmt.Errorf("%s: <!-- %s --> is closed by <!-- /%s -->", path, kind, sub[4]))
			return m
		}
		body, err := s.render(ctx, kind, arg)
		if err != nil {
			errs = errors.Join(errs, fmt.Errorf("%s: %s %s: %w", path, kind, arg, err))
			return m
		}
		return fmt.Appendf(nil, "<!-- %s %s -->\n%s<!-- /%s -->", kind, arg, body, kind)
	})
	return out, errs
}

func (s *syncer) render(ctx context.Context, kind, arg string) (string, error) {
	switch kind {
	case "include":
		return include(arg)
	case "output":
		b, err := os.ReadFile(filepath.Join(arg, dbtpl.Expected))
		if err != nil {
			return "", fmt.Errorf("reading the expected output: %w", err)
		}
		return fence("text", strings.TrimRight(string(b), "\n")), nil
	case "generate":
		return s.generate(ctx, arg)
	}
	return "", fmt.Errorf("no marker named %q", kind)
}

func (s *syncer) generate(ctx context.Context, arg string) (string, error) {
	name, rest, _ := strings.Cut(arg, " ")
	switch name {
	case "databases":
		return s.tbl, nil
	case "tested":
		var b strings.Builder
		for _, d := range s.dbs {
			if d.Tier == "tested" {
				fmt.Fprintf(&b, "- %s, with the scheme `%s`\n", d.Name, d.Scheme)
			}
		}
		return b.String(), nil
	case "help":
		h, ok := s.help[rest]
		if !ok {
			var err error
			if h, err = dbtpl.Help(ctx, s.bin, rest); err != nil {
				return "", err
			}
			s.help[rest] = h
		}
		return fence("text", h), nil
	case "section":
		doc, heading, ok := strings.Cut(rest, "#")
		if !ok {
			return "", errors.New("section needs DOC#HEADING")
		}
		body, err := dbtpl.Section(s.src, doc, heading)
		if err != nil {
			return "", err
		}
		return body + "\n", nil
	}
	return "", fmt.Errorf("no generator named %q", name)
}

func fence(lang, text string) string {
	return "```" + lang + "\n" + text + "\n```\n"
}

// langs maps the extension of a file to the language of its code block.
var langs = map[string]string{
	".go":    "go",
	".sql":   "sql",
	".sh":    "sh",
	".json":  "json",
	".yaml":  "yaml",
	".dot":   "text",
	".md":    "md",
	".patch": "diff",
}

func include(arg string) (string, error) {
	file, sel, _ := strings.Cut(arg, "#")
	b, err := os.ReadFile(file)
	if err != nil {
		return "", fmt.Errorf("reading the file: %w", err)
	}
	text := string(b)
	if name, ok := strings.CutPrefix(sel, "decl:"); ok {
		if text, err = decl(file, b, name); err != nil {
			return "", err
		}
	} else if sel != "" {
		return "", fmt.Errorf("unknown selector %q", sel)
	}
	lang, ok := langs[filepath.Ext(file)]
	if !ok {
		lang = "text"
	}
	// A code block of Markdown cannot hold its own fence.
	if strings.Contains(text, "```") {
		return "", errors.New("the file holds a code fence")
	}
	return fence(lang, strings.TrimRight(text, "\n")), nil
}

// decl returns the top level declaration name of the Go file, with its doc
// comment. name is a function or a type, or TYPE.METHOD for a method.
func decl(file string, src []byte, name string) (string, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, parser.ParseComments)
	if err != nil {
		return "", fmt.Errorf("parsing %s: %w", file, err)
	}
	recv, fn, isMethod := strings.Cut(name, ".")
	if !isMethod {
		fn = recv
	}
	for _, d := range f.Decls {
		var doc *ast.CommentGroup
		switch d := d.(type) {
		case *ast.FuncDecl:
			if d.Name.Name != fn || (d.Recv != nil) != isMethod || (isMethod && recvName(d) != recv) {
				continue
			}
			doc = d.Doc
		case *ast.GenDecl:
			if isMethod || !declares(d, fn) {
				continue
			}
			doc = d.Doc
		default:
			continue
		}
		start := d.Pos()
		if doc != nil {
			start = doc.Pos()
		}
		return string(src[fset.Position(start).Offset:fset.Position(d.End()).Offset]), nil
	}
	return "", fmt.Errorf("%s declares no %s", file, name)
}

// recvName returns the name of the type of the receiver of a method.
func recvName(d *ast.FuncDecl) string {
	t := d.Recv.List[0].Type
	if s, ok := t.(*ast.StarExpr); ok {
		t = s.X
	}
	if id, ok := t.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

// declares says whether the declaration of a type, a constant or a variable
// declares name.
func declares(d *ast.GenDecl, name string) bool {
	for _, spec := range d.Specs {
		switch s := spec.(type) {
		case *ast.TypeSpec:
			if s.Name.Name == name {
				return true
			}
		case *ast.ValueSpec:
			for _, n := range s.Names {
				if n.Name == name {
					return true
				}
			}
		}
	}
	return false
}
