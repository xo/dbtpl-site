---
title: Write a template of your own
description: Write a dbtpl template from nothing, a Go file and a text template, that turns a database schema into a Markdown page with one table for each database table.
sidebar:
  order: 6
---

A template does not have to write Go. This one writes a Markdown page that lists the tables of a schema and their columns. It is two files in a folder named `markdown`.

## The Go file

The Go file registers the template with a function `Init`. It says that the template works in schema mode, and it emits one file, `schema.md`, for each schema. `Partial` names the text template that writes the file, and `Data` is what the text template reads.

<!-- include examples/markdown-template/markdown/markdown.go -->
```go
//go:build dbtpl

package markdown

import (
	"context"
	"text/template"

	xo "github.com/xo/dbtpl/types"
)

// Init registers the template.
func Init(ctx context.Context, f func(xo.TemplateType)) error {
	f(xo.TemplateType{
		Modes: []string{"schema"},
		Funcs: func(ctx context.Context, _ string) (template.FuncMap, error) {
			return template.FuncMap{}, nil
		},
		Process: func(ctx context.Context, _ string, set *xo.Set, emit func(xo.Template)) error {
			for _, schema := range set.Schemas {
				emit(xo.Template{
					Partial:  "schema",
					Dest:     "schema.md",
					SortName: schema.Name,
					Data:     schema,
				})
			}
			return nil
		},
	})
	return nil
}
```
<!-- /include -->

dbtpl runs the file with its own Go interpreter. The build constraint `dbtpl` keeps `go build` from building it with your package. `go mod tidy` still reads its imports and adds dbtpl to your `go.mod`. The folder of this example holds a `go.mod` of its own to stop that.

## The text template

The file name ends in `.tpl`. It defines `schema`, the partial that the Go file names. `.Data` is the schema, with its tables, and each table has its columns.

<!-- include examples/markdown-template/markdown/schema.dbtpl.md.tpl -->
```text
{{ define "schema" -}}
{{ $s := .Data -}}
# Schema {{ $s.Name }}
{{ range $s.Tables }}
## {{ .Name }}

| Column | Type | Null |
| --- | --- | --- |
{{ range .Columns -}}
| {{ .Name }} | {{ .Type.Type }} | {{ if .Type.Nullable }}yes{{ else }}no{{ end }} |
{{ end -}}
{{ end -}}
{{ end }}
```
<!-- /include -->

## Run it

`--src` names the folder. The name of the folder becomes the name of the template.

<!-- include examples/markdown-template/run.sh -->
```sh
mkdir models
dbtpl schema moderncsqlite:app.db -o models --src markdown
ls models
```
<!-- /include -->

<!-- output examples/markdown-template -->
```text
schema.md
```
<!-- /output -->

<!-- include examples/markdown-template/models/schema.md -->
```md
# Schema main

## authors

| Column | Type | Null |
| --- | --- | --- |
| author_id | integer | no |
| name | text | no |

## books

| Column | Type | Null |
| --- | --- | --- |
| book_id | integer | no |
| author_id | integer | no |
| isbn | text | no |
| title | text | no |
| year | integer | no |
```
<!-- /include -->

## What a template can read

The `yaml` template prints everything that a template can read, so run it first to see the fields of your schema. See [Write JSON, YAML, a diagram or a CREATE script](/guides/other-templates/). The Go types are in [types.go](https://github.com/xo/dbtpl/blob/main/types/types.go): `Set`, `Schema`, `Table`, `Field`, `Index`, `ForeignKey`, `Enum`, `Proc` and `Query`.

A template can also add flags of its own and template functions. The built in templates show how, and `dbtpl dump` writes them for you. See [Change the built in templates](/guides/custom-templates/).
