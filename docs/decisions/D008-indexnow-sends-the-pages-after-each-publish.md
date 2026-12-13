# D8. IndexNow sends the pages after each publish

Status: Proposed.

This is D8 of `dbmeta-site`. The key is not a secret, so it is the name of
one file of 32 hexadecimal digits in `public/`, and the file holds the same
digits. The workflow runs the job `indexnow` after the job `deploy`.
`scripts/indexnow.mjs` reads the addresses from the sitemap and sends them to
`https://api.indexnow.org/indexnow` in one request. The job can fail without
failing the publish, because the pages are already live.

The key of this site was made for it and is not the key of `dbmeta-site`. To
change the key, delete the file in `public/` and make one with a new name and
the same name as its body.
