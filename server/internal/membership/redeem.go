package membership

import (
	"fmt"
	p "sakura/server/internal/platform"
	v "sakura/server/internal/verification"
)

func redeem(r p.Request) (any, error) {
	var b struct{ Code string }
	if e := r.Decode(&b); e != nil {
		return nil, e
	}
	if e := v.Limit(r, fmt.Sprintf("redeem:%d", r.User.ID), 60, 10); e != nil {
		return nil, e
	}
	return activate(r.Context(), r.DB, r.User.ID, b.Code)
}
