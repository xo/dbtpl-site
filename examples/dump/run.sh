mkdir models tpl
dbtpl dump -t yaml tpl
ls tpl
cat tpl/dbtpl.dbtpl.yaml.tpl
dbtpl schema moderncsqlite:app.db -o models --src tpl
