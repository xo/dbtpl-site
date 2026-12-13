mkdir models
dbtpl schema moderncsqlite:app.db -o models \
  --go-pkg store --go-initialism ISBN
