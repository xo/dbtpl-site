mkdir models
dbtpl schema sqlite:app.db -o models
dbtpl query sqlite:app.db -o models -M -B -2 \
  -T BookByYear -F BooksSince < query.sql
echo "SELECT title FROM books WHERE isbn = %%isbn string%%" |
  dbtpl query sqlite:app.db -o models -M -B -2 -1 -l \
    -T BookTitle -F BookTitleByISBN
ls models
