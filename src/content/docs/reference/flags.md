---
title: Flags of the dbtpl command
description: The commands of dbtpl, schema, query and dump, and every flag of each, as dbtpl prints them with --help. A program copies the help text to this page.
sidebar:
  order: 3
---

This page holds what dbtpl prints for `--help`. A program runs dbtpl and copies the text here, so it is the help of the dbtpl that the site documents.

## dbtpl

<!-- generate help -->
```text
dbtpl the templated code generator for databases.

Usage:
  dbtpl [flags] [command] [args]

Available Commands:
  completion  generate completion script for a specified shell
  dump        dump template to path
  help        show help for any command
  query       generate code for a database query from a template
  schema      generate code for a database schema from a template
  version     show dbtpl version information

Flags:
  -v, --verbose  enable verbose output
      --version  show version, then exit
  -h, --help     show help, then exit

Use "dbtpl [command] --help" for more information about a command.
```
<!-- /generate -->

## dbtpl schema

<!-- generate help schema -->
```text
Generate code for a database schema from a template.

Usage:
  dbtpl schema [flags] <database url>

Flags:
  -s, --schema string               database schema name
  -o, --out string                  out path (default: models)
  -a, --append                      enable append mode (dependent on template support)
  -S, --single string               output all contents to the specified file
  -D, --debug                       debug generated code (writes generated code to disk without
                                    post processing)
  -k, --fk-mode string              foreign key resolution mode (default: smart)
  -i, --include glob                include types (repeatable)
  -e, --exclude glob                exclude types (repeatable)
  -j, --use-index-names             use index names as defined in schema for generated code
  -t, --template string             template type (default: go)
  -d, --src string                  template source directory
      --createdb-fmt string         fmt command
      --createdb-fmt-opts string    fmt options (repeatable)
      --createdb-constraint         enable constraint name in output
      --createdb-escape string      escape mode <none|types|all> (default: none)
      --createdb-engine string      mysql table engine (default: InnoDB)
      --[no-]createdb-trim-comment  trim leading comment from views and procs
      --dot-defaults string         default statements (default: node [shape=none, margin=0])
      --dot-bold                    bold header row
      --dot-color string            header color (default: lightblue)
      --dot-row string              row value template (default: {{ .Name }}: {{ .Type.Type }})
      --[no-]dot-direction          enable edge directions
      --dot-edge-label string       edge label: the foreign key name, its columns, or none
                                    <name|columns|none> (default: name)
  -2, --go-not-first                disable package file (ie. not first generated file)
      --go-int32 string             int32 type (default: int)
      --go-uint32 string            uint32 type (default: uint)
      --go-pkg string               package name
      --go-tag string               build tags (repeatable)
      --go-import string            package imports (repeatable)
      --go-uuid string              uuid type package (default: uuid)
      --go-custom string            package name for custom types
      --go-conflict string          name conflict suffix (default: Val)
      --go-initialism string        add initialism (e.g. ID, API, URI, ...) (repeatable)
      --go-esc string               escape fields <none|schema|table|column|all> (repeatable)
                                    (default: none)
  -g, --go-field-tag string         field tag (default: json:"{{ .SQLName }}")
      --go-context string           context mode <only|disable|both> (default: only)
      --go-inject string            insert code into generated file headers
      --go-inject-file string       insert code into generated file headers from a file
      --go-legacy                   enables legacy v1 template funcs
      --go-oracle-type string       oracle driver type <oracle|ora|godror> (default: oracle)
      --json-indent string          indent spacing (default: )
      --json-ugly                   disable indentation
      --[no-]mermaid-pack           put the tables with no relationship in a grid (zuzu.pack)
      --mermaid-layout string       layout of the diagram, such as elk or dagre
      --mermaid-direction string    direction of the diagram <LR|TB|BT|RL> (default: LR)
      --mermaid-edge-label string   relationship label: the foreign key columns, its name, or
                                    none <columns|name|none> (default: columns)
  -h, --help                        show help, then exit
```
<!-- /generate -->

## dbtpl query

<!-- generate help query -->
```text
Generate code for a database query from a template.

Usage:
  dbtpl query [flags] <database url>

Flags:
  -s, --schema string               database schema name
  -o, --out string                  out path (default: models)
  -a, --append                      enable append mode (dependent on template support)
  -S, --single string               output all contents to the specified file
  -D, --debug                       debug generated code (writes generated code to disk without
                                    post processing)
  -Q, --query string                custom database query (uses stdin if not provided)
  -T, --type string                 type name
      --type-comment string         type comment
  -F, --func string                 func name
      --func-comment string         func comment
  -M, --trim                        enable trimming whitespace
  -B, --strip                       enable stripping type casts
  -1, --one                         enable returning single (only one) result
  -l, --flat                        enable returning unstructured (flat) values
  -X, --exec                        enable exec (disables query introspection)
  -I, --interpolate                 enable interpolation of embedded params
  -L, --delimiter string            delimiter used for embedded params (default: %%)
  -Z, --fields string               override field names for results
  -U, --allow-nulls                 allow result fields with NULL values
  -t, --template string             template type (default: go)
  -d, --src string                  template source directory
      --createdb-fmt string         fmt command
      --createdb-fmt-opts string    fmt options (repeatable)
      --createdb-constraint         enable constraint name in output
      --createdb-escape string      escape mode <none|types|all> (default: none)
      --createdb-engine string      mysql table engine (default: InnoDB)
      --[no-]createdb-trim-comment  trim leading comment from views and procs
      --dot-defaults string         default statements (default: node [shape=none, margin=0])
      --dot-bold                    bold header row
      --dot-color string            header color (default: lightblue)
      --dot-row string              row value template (default: {{ .Name }}: {{ .Type.Type }})
      --[no-]dot-direction          enable edge directions
      --dot-edge-label string       edge label: the foreign key name, its columns, or none
                                    <name|columns|none> (default: name)
  -2, --go-not-first                disable package file (ie. not first generated file)
      --go-int32 string             int32 type (default: int)
      --go-uint32 string            uint32 type (default: uint)
      --go-pkg string               package name
      --go-tag string               build tags (repeatable)
      --go-import string            package imports (repeatable)
      --go-uuid string              uuid type package (default: uuid)
      --go-custom string            package name for custom types
      --go-conflict string          name conflict suffix (default: Val)
      --go-initialism string        add initialism (e.g. ID, API, URI, ...) (repeatable)
      --go-esc string               escape fields <none|schema|table|column|all> (repeatable)
                                    (default: none)
  -g, --go-field-tag string         field tag (default: json:"{{ .SQLName }}")
      --go-context string           context mode <only|disable|both> (default: only)
      --go-inject string            insert code into generated file headers
      --go-inject-file string       insert code into generated file headers from a file
      --go-legacy                   enables legacy v1 template funcs
      --go-oracle-type string       oracle driver type <oracle|ora|godror> (default: oracle)
      --json-indent string          indent spacing (default: )
      --json-ugly                   disable indentation
      --[no-]mermaid-pack           put the tables with no relationship in a grid (zuzu.pack)
      --mermaid-layout string       layout of the diagram, such as elk or dagre
      --mermaid-direction string    direction of the diagram <LR|TB|BT|RL> (default: LR)
      --mermaid-edge-label string   relationship label: the foreign key columns, its name, or
                                    none <columns|name|none> (default: columns)
  -h, --help                        show help, then exit
```
<!-- /generate -->

## dbtpl dump

<!-- generate help dump -->
```text
Dump template to path.

Usage:
  dbtpl dump [flags] <out dir>

Flags:
  -t, --template string  template type (default: go)
  -h, --help             show help, then exit
```
<!-- /generate -->

## Flags of a custom template

A template adds its own flags. The flags that start with `--go-`, `--json-`, `--dot-` and `--createdb-` come from the built in templates. For a custom template, run `dbtpl schema --src <folder> --help`.
