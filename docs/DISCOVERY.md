# Discovery

This document says what makes the site easy to find and to use, for search
engines and for AI agents, and who does each step. It follows the discovery
work of `dbmeta-site`, which holds the advice that the maintainers asked for.
D7 holds what this site took from it.

## In this repository

These are done, and the build checks them with `scripts/check-seo.mjs`.

| What                                                            | Where                                                                                                                          |
| --------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------ |
| One title, one description, one canonical address on every page | Starlight, and `scripts/check-seo.mjs`                                                                                         |
| A link preview image, 1200 by 630                               | `public/og.png`, made by `scripts/og.mjs`                                                                                      |
| Structured data in JSON-LD                                      | `src/components/Head.astro`: `SoftwareSourceCode` and `WebSite` on the home page, `TechArticle` and `BreadcrumbList` on a page |
| A sitemap                                                       | `@astrojs/sitemap`, at `/sitemap-index.xml`                                                                                    |
| `robots.txt` that names the AI crawlers                         | `src/pages/robots.txt.ts`                                                                                                      |
| A Markdown twin of every page                                   | `src/pages/[...slug].md.ts`, and a link in the head                                                                            |
| `llms.txt` and `llms-full.txt`                                  | `src/pages/llms.txt.ts`, `src/pages/llms-full.txt.ts`                                                                          |
| The databases as JSON                                           | `public/api/databases.json`, made by `cmd/sync`                                                                                |
| Search in the browser                                           | Pagefind, which Starlight builds                                                                                               |
| IndexNow                                                        | `public/<key>.txt`, `scripts/indexnow.mjs` and the job `indexnow` of the workflow. See D8                                      |

## The content that is found

Search engines and agents match a question. The guides are named as a
developer asks: generate Go code from a database schema, generate Go code from
a SQL query, leave out the columns that the database sets. Each opens with the
answer, then the command, then the files that dbtpl wrote.

## Steps for the maintainers

Each step says who does it. A hosting step belongs to the session that sets up
the infrastructure.

1. Set the website field of `xo/dbtpl` on GitHub to `https://dbtpl.xoxo.sh`,
   and put the link on the first lines of its README.
2. Link to the site from the README of `xo/dbmeta` and from the site of
   dbmeta, which names dbtpl.
3. Hosting: publish `dist/`, and meet the list in [DEPLOY.md](DEPLOY.md).
4. Hosting: submit `https://dbtpl.xoxo.sh/sitemap-index.xml` in Google Search
   Console. The DNS record that verifies `xoxo.sh` covers every subdomain.
5. Hosting: add the site in Bing Webmaster Tools. Import it from Search
   Console.
6. Announce a release of dbtpl with a link to the guide that matters for it.

## What is not worth doing

- A meta keywords tag. No engine reads it.
- A model context protocol server. `/api/databases.json` is a file, and a
  file is enough until a person needs a protocol.
- Blocking the AI crawlers. dbtpl is open source, and a reader who asks an
  agent for a Go code generator for a database must find it.
