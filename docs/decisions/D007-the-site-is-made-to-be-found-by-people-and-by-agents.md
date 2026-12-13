# D7. The site is made to be found by people and by agents

Status: Proposed.

The site takes the discovery work of `dbmeta-site`, D5 there, which holds the
advice of two flagship models that the maintainers asked.

- Every page has its own title, description and canonical address, and a
  sitemap lists the pages.
- `robots.txt` allows every crawler, and names the crawlers of AI products.
- Structured data in JSON-LD: `SoftwareSourceCode` for the project and
  `TechArticle` with `BreadcrumbList` for a page.
- A link preview image that is made from text.
- A Markdown twin of every page, `llms.txt` and `llms-full.txt`.
- Pages named as a developer searches.

`scripts/check-seo.mjs` checks what the repository controls.
`docs/DISCOVERY.md` lists the steps for the maintainers.
