, blocks AS (
    SELECT block_id,min(path) AS first_path,
           CASE WHEN $5::boolean THEN random() ELSE 0 END AS shuffle
    FROM grouped GROUP BY block_id
), numbered AS (
    SELECT g.id,
           dense_rank() OVER w AS block_no,
           row_number() OVER (ORDER BY b.shuffle,b.first_path,b.block_id,g.path,g.id) AS pos
    FROM grouped g JOIN blocks b USING(block_id)
    WINDOW w AS (ORDER BY b.shuffle,b.first_path,b.block_id)
), selection AS (
    SELECT id,pos FROM numbered
    WHERE CASE WHEN $8::boolean THEN block_no ELSE pos END > $7::bigint
      AND CASE WHEN $8::boolean THEN block_no ELSE pos END <= $7::bigint+$6::bigint
)
