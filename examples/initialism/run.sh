mkdir models
dbtpl schema sqlite:app.db -o models \
  --go-pkg store --go-initialism ISBN
