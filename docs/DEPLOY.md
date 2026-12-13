# Deploy

The site is the folder `dist/` that `pnpm run build` makes. It is plain files,
and any static host serves it. GitHub Pages hosts it at `dbtpl.xoxo.sh`. This
document says what the build needs and what the host must do.

## The build

```bash
pnpm install --frozen-lockfile
pnpm run build
```

The build needs no Go and no dbtpl. The pages and `public/api/databases.json`
are committed, and `cmd/sync` writes them before the commit.

| Variable   | What it sets                                                                | Default                 |
| ---------- | --------------------------------------------------------------------------- | ----------------------- |
| `SITE_URL` | the address of the site, for the sitemap, the canonical links and the twins | `https://dbtpl.xoxo.sh` |

## What the host must do

1. Serve `dist/` at `https://dbtpl.xoxo.sh`, over HTTPS, with compression.
2. Serve a path with no file extension as the `index.html` of its folder.
3. Serve `*.md` as `text/markdown; charset=utf-8`, and `llms.txt` and
   `llms-full.txt` as `text/plain; charset=utf-8`.
4. Never send `X-Robots-Tag: noindex` for this host, and never put a bot
   challenge in front of `robots.txt`, `sitemap-index.xml`, a page or a twin.
5. Send `Cache-Control: public, max-age=300` for HTML and the twins, and a long
   `max-age` with `immutable` for `/_astro/`.

[DISCOVERY.md](DISCOVERY.md) lists the steps after the first publish.

## GitHub Pages

`.github/workflows/site.yml` runs `scripts/precommit.sh` for every push and
pull request. It checks out `xo/dbtpl` at `DBTPL_REF` into `.dbtpl` and sets
`DBTPL_SRC` to it (D4). On `main`, it then publishes `dist/` to GitHub Pages,
when the variable `PAGES_ENABLED` of the repository is `true`. The Pages
setting of the repository must use "GitHub Actions" as its source.
`public/CNAME` holds `dbtpl.xoxo.sh`, the custom domain (D9).
