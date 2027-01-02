CROSS JOIN LATERAL (
 SELECT (array_agg(t.paper_section_id ORDER BY p.position)
             FILTER (WHERE t.submitted_at IS NULL))[1] AS section,
        (array_agg(CASE WHEN t.started_at IS NULL THEN 'waiting' ELSE 'started' END ORDER BY p.position)
             FILTER (WHERE t.submitted_at IS NULL))[1] AS state,
        count(t.started_at)+count(t.submitted_at) AS revision
 FROM attempt_sections t JOIN paper_sections p ON p.id=t.paper_section_id
 WHERE t.attempt_id=a.id
) s
