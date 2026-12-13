mkdir models tpl
dbtpl dump tpl
patch -p0 < table-name.patch
dbtpl schema moderncsqlite:app.db -o models --src tpl
