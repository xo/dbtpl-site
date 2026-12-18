mkdir models
dbtpl schema sqlite:app.db -o models --src markdown
ls models
