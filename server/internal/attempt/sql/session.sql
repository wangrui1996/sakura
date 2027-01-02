SELECT a.mode, a.status,
       coalesce(a.exam_scope=$4 AND a.exam_key_hash=sha256(convert_to($3,'UTF8'))
                AND a.session_version::text=$5,false),
       coalesce($6::int>0 AND a.status='submitted'
                AND a.submitted_at < now()-$6::int*interval '24 hours',false)
       /*phase*/
FROM attempts a
/*probe*/
WHERE a.id=$1 AND a.user_id=$2
