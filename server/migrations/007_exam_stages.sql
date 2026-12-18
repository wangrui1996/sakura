-- started_at 从计划时间改为实际开始时间，空值表示等待开始。
ALTER TABLE attempt_sections ALTER COLUMN started_at DROP NOT NULL,
    DROP COLUMN deadline_at, ADD COLUMN submitted_at timestamptz;
UPDATE attempt_sections s SET submitted_at=a.submitted_at
FROM attempts a WHERE a.id=s.attempt_id AND a.status='submitted';
UPDATE attempt_sections s SET started_at=NULL
WHERE s.submitted_at IS NULL AND EXISTS (
    SELECT 1 FROM attempt_sections earlier
    WHERE earlier.attempt_id=s.attempt_id AND earlier.started_at<s.started_at
);
CREATE UNIQUE INDEX one_running_section ON attempt_sections(attempt_id)
    WHERE started_at IS NOT NULL AND submitted_at IS NULL;
