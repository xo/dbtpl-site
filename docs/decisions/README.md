# Decisions

Every decision of this project is a file in this folder, one for each
decision, named by its number and its title. This table is the index. Find
the number here, then open the file.

Each file opens with its status. "Decided" means a maintainer chose it.
"Proposed" means an agent suggested it and no maintainer has confirmed it.
"Open" means nobody has chosen yet. A decision that changes an earlier one
says so in its status, as "Amends D1", and the earlier one says it back, as
"Amended by D3". Read the status before the decision.

A new decision gets the next number and a file of its own, named
`D<nnn>-<title>.md` with the number in three digits. Add its row here.
`TestTheDecisionIndexIsComplete` fails when a decision has no row or a row is
wrong.

| #                                                                          | Decision                                                     | Status                   |
| -------------------------------------------------------------------------- | ------------------------------------------------------------ | ------------------------ |
| [D1](D001-every-xo-repository-is-set-up-for-coding-agents-the-same-way.md) | Every xo repository is set up for coding agents the same way | Decided                  |
| [D2](D002-the-site-follows-dbmeta-site-and-is-static.md)                   | The site follows dbmeta-site and is static                   | Decided                  |
| [D3](D003-an-example-is-a-folder-that-a-test-runs-against-sqlite.md)       | An example is a folder that a test runs against SQLite       | Decided                  |
| [D4](D004-ci-builds-dbtpl-from-its-main-branch.md)                         | CI builds dbtpl from its main branch                         | Proposed. Amended by D13 |
| [D5](D005-the-facts-of-dbtpl-come-from-its-own-documents.md)               | The facts of dbtpl come from its own documents               | Proposed                 |
| [D6](D006-the-pages-load-nothing-from-another-host.md)                     | The pages load nothing from another host                     | Proposed                 |
| [D7](D007-the-site-is-made-to-be-found-by-people-and-by-agents.md)         | The site is made to be found by people and by agents         | Proposed                 |
| [D8](D008-indexnow-sends-the-pages-after-each-publish.md)                  | IndexNow sends the pages after each publish                  | Proposed                 |
| [D9](D009-the-site-is-at-https-dbtpl-xoxo-sh.md)                           | The site is at https://dbtpl.xoxo.sh                         | Proposed                 |
| [D10](D010-the-mark-is-a-drum-between-template-braces.md)                  | The mark is a drum between template braces                   | Proposed                 |
| [D11](D011-an-example-reaches-sqlite-as-sqlite-app-db.md)                  | An example reaches SQLite as sqlite:app.db                   | Decided                  |
| [D12](D012-every-page-has-the-layout-of-the-other-sites-of-xo.md)          | Every page has the layout of the other sites of xo           | Decided                  |
| [D13](D013-ci-builds-dbtpl-from-a-release.md)                              | CI builds dbtpl from a release                               | Decided. Amends D4       |
