package question

// These expressions require attempt_items aliased as i. The caller selects
// eligible rows. Unanswered questions remain in the accuracy denominator.
const CorrectCount = "count(*) filter(where i.result='correct')"
const AccuracyPercent = "round(100.0*" + CorrectCount + "/nullif(count(*),0),2)"
