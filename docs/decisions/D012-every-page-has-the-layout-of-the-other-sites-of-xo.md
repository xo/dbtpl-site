# D12. Every page has the layout of the other sites of xo

Status: Decided.

The maintainers decided on 2026-12-19 that every site of xo has one layout.
usql.app and hail.xoxo.sh have it, and this site follows them:

- Every page has the sidebar, the home page too. On a phone, every page has
  the menu button. So the home page does not use `template: splash`.
- The content has the same left edge and the same width, 50rem, on every
  page. A page with no table of contents keeps the same columns.
- The table of contents at the right is 14rem wide, `--dbtpl-toc-width` in
  `src/styles/site.css`.
- On the home page, the mark is above the tagline, at the same left edge.
  On a phone, it is 5rem wide.
- No page scrolls sideways on a phone. A wide table or a plain `pre` scrolls
  inside its own box.
- No page has an "Edit page" link. The maintainers removed it on
  2026-12-19, because the other sites have none.

The rules for the columns come from `src/styles/site.css` of usql-site. The
colors of this site do not change.

The other sites show the full logo of the project in place of the title.
dbtpl has no full logo, only the mark of D10, so the header keeps the mark
and the title.
