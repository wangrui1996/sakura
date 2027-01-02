package learning

import (
	p "sakura/server/internal/platform"
	"strconv"
	"strings"
)

func progressList(r p.Request, k itemKind) (any, error) {
	level, err := r.CatalogLevel()
	if err != nil {
		return nil, err
	}
	unit, err := optionalUnitID(r)
	if err != nil {
		return nil, err
	}
	if err = requireUnit(r, unit, k, level); err != nil {
		return nil, err
	}
	if r.URL.Query().Has("question_id") {
		return linkedItems(r, k, unit)
	}
	state := r.URL.Query().Get("state")
	switch state {
	case "", "all", "learned", "unlearned", "favorite":
	default:
		return nil, p.Bad("无效学习状态")
	}
	// Counts are level-wide, even when the requested subset is empty.
	// Keep the filter in SQL so unselected entries never cross the network.
	scope := ` from ` + k.table + ` i join learning_units u on u.id=i.unit_id
        left join ` + k.progress + ` s on s.` + k.key + `=i.id and s.user_id=$1
        where u.level=$2`
	// The UI overlays optimistic edits before filtering. Return those few rows
	// even if the persisted flag currently puts them outside the selected subset.
	args := []any{r.User.ID, level, unit, state, strings.TrimSpace(r.URL.Query().Get("q"))}
	extra := ""
	if raw := r.URL.Query().Get("pending"); raw != "" && state != "" && state != "all" {
		ids := strings.Split(raw, ",")
		if len(ids) > 256 {
			return nil, p.Bad("待同步条目过多")
		}
		for _, v := range ids {
			id, e := strconv.ParseInt(v, 10, 64)
			if e != nil || id <= 0 {
				return nil, p.Bad("知识点编号无效")
			}
		}
		args = append(args, raw)
		extra = " or i.id=any(string_to_array($6,',')::bigint[])"
	}
	rows := `select ` + k.progressColumns() + scope + `
        and ($3::bigint is null or u.id=$3)
        and ($4 in ('','all') or ($4='learned' and coalesce(s.is_learned,false))
            or ($4='unlearned' and not coalesce(s.is_learned,false)) or ($4='favorite' and coalesce(s.is_favorite,false))` + extra + `)
        and ` + k.matches("$5") + `
        order by u.position,i.position`
	if r.URL.Query().Get("summary") != "1" {
		return r.List(rows, args...)
	}
	return p.Object(r.Context(), r.DB, `select json_build_object(
       'summary', (select json_build_object('total',count(*),
          'learned',count(*) filter(where s.is_learned),
          'favorite',count(*) filter(where s.is_favorite))`+scope+`),
       'items',(select coalesce(json_agg(x order by x.unit_position,x.position),'[]') from (`+rows+`) x))`, args...)
}

type progressInput struct {
	Learned  *bool `json:"is_learned"`
	Favorite *bool `json:"is_favorite"`
}

func patchProgress(r p.Request, k itemKind) (any, error) {
	id, err := r.ID("id")
	if err != nil {
		return nil, err
	}
	var b progressInput
	if err = r.Decode(&b); err != nil {
		return nil, err
	}
	if b.Learned == nil && b.Favorite == nil {
		return nil, p.Bad("至少需要 is_learned 或 is_favorite")
	}
	// INSERT SELECT returns no row for a nonexistent item. ON CONFLICT updates only supplied fields,
	// so independent favorite/learned actions cannot overwrite one another; retain first completion time.
	return p.Object(r.Context(), r.DB, `with changed as (
        insert into `+k.progress+` as s (user_id,`+k.key+`,is_learned,is_favorite,learned_at,favorite_at)
        select $1,i.id,coalesce($3::boolean,false),coalesce($4::boolean,false),
            case when $3::boolean then now() else null end,case when $4::boolean then now() end from `+k.table+` i where i.id=$2
        on conflict (user_id,`+k.key+`) do update set
            is_learned=coalesce($3::boolean,s.is_learned),
            is_favorite=coalesce($4::boolean,s.is_favorite),
            learned_at=case when $3::boolean is null then s.learned_at
                when $3::boolean then coalesce(s.learned_at,now()) else null end,
            favorite_at=case when $4::boolean is null then s.favorite_at
                when $4::boolean then coalesce(s.favorite_at,now()) else null end,
            updated_at=now()
        returning `+k.key+` as id,is_learned,is_favorite,learned_at,updated_at,favorite_at
    ) select to_jsonb(changed) from changed`, r.User.ID, id, b.Learned, b.Favorite)
}
