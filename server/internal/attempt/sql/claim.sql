select session_version,
 coalesce(exam_scope=$3 and exam_key_hash=sha256(convert_to($4,'UTF8')) and session_version::text=$5,false),
 coalesce(exam_scope=$3 and exam_key_hash=$6,false)
 from attempts where id=$1 and user_id=$2 and status='active' and mode in ('past_exam','mock_exam') for update
