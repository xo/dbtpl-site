mkdir models
dbtpl schema sqlite:app.db -o models -t json
dbtpl schema sqlite:app.db -o models -t yaml
dbtpl schema sqlite:app.db -o models -t dot
dbtpl schema sqlite:app.db -o models -t mermaid
dbtpl schema sqlite:app.db -o models -t createdb --createdb-fmt ''
ls models
