SELECT $3=ANY(i.option_order), coalesce(i.selected_option_id,0), i.result IS NOT NULL,
       CASE WHEN $4::boolean THEN EXISTS (
          SELECT FROM paper_items pi
          JOIN paper_groups g ON g.id=pi.group_id
          JOIN attempt_sections s ON s.attempt_id=i.attempt_id AND s.paper_section_id=g.section_id
          WHERE pi.id=i.paper_item_id AND s.started_at IS NOT NULL AND s.submitted_at IS NULL
       ) ELSE true END
FROM attempt_items i WHERE i.attempt_id=$1 AND i.id=$2
