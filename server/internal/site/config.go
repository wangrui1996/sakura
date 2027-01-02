package site

import (
	"encoding/json"
	"net/mail"
	p "sakura/server/internal/platform"
)

type config struct {
	Contact, Support                bool
	Email, ContactText, SupportText string
	Images                          []string
}

func read(r p.Request) (config, error) {
	var c config
	var data []byte
	e := r.DB.QueryRowContext(r.Context(), "select site||jsonb_build_object('Images',array(select provider from site_images)) from console_settings").Scan(&data)
	if e == nil {
		e = json.Unmarshal(data, &c)
	}
	return c, e
}
func save(section string) p.Handler {
	return func(r p.Request) (any, error) {
		var c config
		if e := r.Decode(&c); e != nil {
			return nil, e
		}
		if section == "contact" && (c.Contact || c.Email != "") {
			if a, e := mail.ParseAddress(c.Email); e != nil || a.Address != c.Email {
				return nil, p.Bad("请输入有效联系邮箱")
			}
		}
		patch := map[string]any{"Support": c.Support, "SupportText": c.SupportText}
		if section == "contact" {
			patch = map[string]any{"Contact": c.Contact, "Email": c.Email, "ContactText": c.ContactText}
		}
		data, err := json.Marshal(patch)
		if err != nil {
			return nil, err
		}
		e := p.UpdateSetting(r.Context(), r.DB, p.Conflict("站点配置不存在，请刷新"), "update console_settings set site=site||$1::jsonb", data)
		return true, e
	}
}
