SELECT
  a.name AS author_name,
  b.title,
  b.year
FROM books b
  JOIN authors a ON a.author_id = b.author_id
WHERE b.year >= %%year int%%
ORDER BY b.year
