mkdir models
dbtpl schema sqlite:app.db -o models \
  -e '*.created_at' -e '*.modified_at'
