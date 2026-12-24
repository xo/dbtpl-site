# Contributing

## Setup

You need Node.js 22.23.4 or later, pnpm 12.26.0, Go 1.27.1 or later, bash,
and a checkout of [dbtpl](https://github.com/xo/dbtpl).

```bash
git clone https://github.com/xo/dbtpl ../dbtpl
export DBTPL_SRC=$PWD/../dbtpl
pnpm install
pnpm run dev
```

The site uses pnpm only. `package.json` names pnpm in `devEngines`, so npm
refuses to install the packages or to run a script. `pnpm-lock.yaml` is the
only lock file, and `pnpm-workspace.yaml` holds the settings of pnpm.

`pnpm run build` needs no Go and no dbtpl. The Go commands and the tests need
`DBTPL_SRC`. They build dbtpl from that folder with the tags
`no_drivers moderncsqlite`, so the build needs no C compiler. To use a binary
that you built, set `DBTPL` to its path.

## Change a page

Open the page in `src/content/docs/`. [docs/CONTENT.md](docs/CONTENT.md) says
how a page is written and how to add an example. After you change an example,
or after dbtpl changes, run:

```bash
go test ./examples -update
go run ./cmd/sync
```

The first command runs each example and writes what dbtpl wrote into the
folder of the example. The second command copies the files of the examples
and the facts of dbtpl into the pages.

## Before you open a pull request

```bash
bash scripts/precommit.sh
```

The last line says whether the change passes.

## Follow a release of dbtpl

CI builds the release of `xo/dbtpl` that `DBTPL_REF` names in
`.github/workflows/site.yml` (D13). When dbtpl makes a release, set
`DBTPL_REF` to its tag. Then check out the same tag in the folder that
`DBTPL_SRC` names, and run:

```bash
go test ./examples -update
go run ./cmd/sync
```

Read the diff. A change in an output is a change that a reader will see.
Update the prose that describes it, and a count of drivers if the table of
dbtpl changed. A test tells you which.

## Rules

- One pull request does one thing.
- A durable choice gets a decision in `docs/decisions/`.
- Known work goes in `docs/BACKLOG.md`, with the next `W` number.
- Never commit a password, a token, or the address of a private server.

## Agent skills

The repository carries two agent skills. A skill is a set of instructions that
a coding agent loads for a task. `simple-english` sets how prose is written,
and `go-pedantry` sets how Go is written. The standing rules in
[AGENTS.md](AGENTS.md) say when to load each. `skills-lock.json` names the
source of each skill, and the two copies in `.agents/skills` and
`.claude/skills` must be the same. To install or update a skill, run its
command in the repository root:

```bash
pnpm dlx skills@1.7.0 add AminBlg/SimpleEnglish --skill simple-english --agent codex claude-code --copy -y
pnpm dlx skills@1.7.0 add oborchers/fractional-cto --skill go-pedantry --agent codex claude-code --copy -y
```

Keep `--copy`. Without it, the command writes `.claude/skills/<name>` as a
symbolic link, and `TestSkillsAreCopies` fails (D1).
