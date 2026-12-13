mkdir models
dbtpl schema moderncsqlite:app.db -o models -t json
dbtpl schema moderncsqlite:app.db -o models -t yaml
dbtpl schema moderncsqlite:app.db -o models -t dot
dbtpl schema moderncsqlite:app.db -o models -t mermaid
dbtpl schema moderncsqlite:app.db -o models -t createdb --createdb-fmt ''
ls models
