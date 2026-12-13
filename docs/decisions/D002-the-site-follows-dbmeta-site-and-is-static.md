# D2. The site follows dbmeta-site and is static

Status: Decided.

The maintainers decided on 2026-12-12, in D008 of `xo/dbtpl`, that the site
lives in its own repository and follows the layout of the other `xo` sites,
which came from `chromedp-site`. So the site is static, Astro and Starlight
build it, and pnpm manages its packages. Its layout is the layout of
`dbmeta-site`: the same documents, the same checks of the built pages, the
same Markdown twins and the same workflow.
