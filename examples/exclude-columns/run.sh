mkdir models
dbtpl schema moderncsqlite:app.db -o models \
  -e '*.created_at' -e '*.modified_at'
