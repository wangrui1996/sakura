package maintenance

// Delete only operational state. Learning history and answers are never swept.
// Keep expired sessions for one day to distinguish expiration from displacement.
var jobs = []struct{ name, query string }{
	{"claims", `delete from exam_claims c where not exists(select from user_sessions s where s.scope=c.scope and s.expires_at>now())`},
	{"users", `delete from user_sessions where expires_at<now()-interval '1 day'`},
	{"admins", `delete from admin_sessions where expires_at<now()-interval '1 day'`},
	{"challenges", `delete from auth_challenges where expires_at<=now()`},
	{"limits", `delete from auth_limits where expires_at<=now()`},
}
