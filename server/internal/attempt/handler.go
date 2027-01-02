package attempt

import (
	"sakura/server/internal/permission"
	p "sakura/server/internal/platform"
)

func detail(resultOnly bool) p.Handler {
	return func(r p.Request) (any, error) {
		id, err := r.ID("id")
		if err != nil {
			return nil, err
		}
		grant, err := permission.For(r)
		if err != nil {
			return nil, err
		}
		page, err := r.ItemPage()
		if err != nil {
			return nil, err
		}
		return newService(r).view(id, grant.HistoryDays, resultOnly, page)
	}
}

func answer(r p.Request) (any, error) {
	id, err := r.ID("id")
	if err != nil {
		return nil, err
	}
	item, err := r.ID("item")
	if err != nil {
		return nil, err
	}
	var b answerInput
	if err = r.Decode(&b); err != nil {
		return nil, err
	}
	if b.Option == nil {
		return nil, p.Bad("请选择答案")
	}
	return newService(r).answer(id, item, *b.Option, b.Expected)
}

func submit(r p.Request) (any, error) {
	id, err := r.ID("id")
	if err != nil {
		return nil, err
	}
	s := newService(r)
	fresh, err := s.submit(id)
	if err != nil {
		return nil, err
	}
	if !fresh {
		// An old submission is a history read, including permission limits.
		grant, e := permission.For(r)
		if e != nil {
			return nil, e
		}
		return s.view(id, grant.HistoryDays, true, p.ItemPage{})
	}
	return s.result(id)
}

func changeSection(submitting bool) p.Handler {
	return func(r p.Request) (any, error) {
		id, err := r.ID("id")
		if err != nil {
			return nil, err
		}
		section, err := r.ID("section")
		if err != nil {
			return nil, err
		}
		page, err := r.ItemPage()
		if err != nil {
			return nil, err
		}
		return newService(r).changeSection(id, section, submitting, page)
	}
}
