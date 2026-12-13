# dbtpl-site

The site of [dbtpl](https://github.com/xo/dbtpl), at
[dbtpl.xoxo.sh](https://dbtpl.xoxo.sh). dbtpl reads a database schema or a
SQL query and writes Go code, JSON, YAML, Graphviz and Mermaid diagrams
and CREATE scripts from templates, for 47 drivers. The site teaches it with examples
that a test runs, so every output on it is real.

The site is static. Astro and Starlight build it, and its pages are Markdown
files in `src/content/docs/`.

## Run it

You need Node.js 22.23.4 or later and pnpm 12.26.0.

```sh
pnpm install
pnpm run dev
```

The examples need Go 1.27.1 or later and a checkout of dbtpl. See
[CONTRIBUTING.md](CONTRIBUTING.md).

```sh
DBTPL_SRC=../dbtpl go test ./examples
```

## For agents

The site gives every page as Markdown for coding agents: `/llms.txt`,
`/llms-full.txt`, the address of a page with `.md`, and
`/api/databases.json`. An agent that works on this repository reads
[AGENTS.md](AGENTS.md) first.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

MIT. See [LICENSE](LICENSE).
