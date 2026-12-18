mkdir models tpl
dbtpl dump tpl
patch -p0 < table-name.patch
dbtpl schema sqlite:app.db -o models --src tpl
