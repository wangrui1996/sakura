package mail

import (
	"bytes"
	"database/sql"
	"encoding/json"
	p "sakura/server/internal/platform"
)

type Config struct {
	Enabled, Verify                              bool
	Host, Port, ServerName, Username, From, Name string
}

type Settings struct {
	Mail        Config
	Email       string
	MFA         bool
	Revision    int64
	Secret      []byte `json:"-"`
	HasPassword bool
}

func Read(r p.Request) (Settings, error) {
	var c Settings
	var b []byte
	e := r.DB.QueryRowContext(r.Context(), "select smtp,secret,email,mfa,revision from console_settings").Scan(&b, &c.Secret, &c.Email, &c.MFA, &c.Revision)
	if e == nil {
		e = json.Unmarshal(b, &c.Mail)
	}
	c.HasPassword = bytes.HasPrefix(c.Secret, []byte(passwordPrefix)) && len(c.Secret) > len(passwordPrefix)
	return c, e
}

// The marker distinguishes plaintext from previously stored ciphertext.
// It provides no confidentiality. Never expose Secret in API responses.
const passwordPrefix = "smtp-plain:"

func (c *Settings) SetPassword(pass string) {
	if pass == "" {
		return
	}
	c.Secret = []byte(passwordPrefix + pass)
	c.HasPassword = true
}

func (c Settings) Sender() (*SMTP, error) {
	pass, ok := bytes.CutPrefix(c.Secret, []byte(passwordPrefix))
	if !ok || len(pass) == 0 {
		return nil, p.Bad("请在邮件设置中重新填写 SMTP 密码")
	}
	m, e := c.Mail.Client(string(pass))
	if e != nil {
		return nil, p.Bad(e.Error())
	}
	return m, nil
}

// Validate the saved transport locally. SMTP delivery is verified separately.
func (c Settings) VerificationSender() (*SMTP, error) {
	if !c.Mail.Enabled || c.Email == "" {
		return nil, p.Bad("请先配置邮件服务和管理员邮箱")
	}
	return c.Sender()
}

func (c Settings) Save(r p.Request) error {
	if c.MFA || c.Mail.Verify {
		if _, err := c.VerificationSender(); err != nil {
			return err
		}
	}
	data, err := json.Marshal(c.Mail)
	if err != nil {
		return err
	}
	return r.Tx(func(tx *sql.Tx) error {
		e := p.UpdateSetting(r.Context(), tx, p.Conflict("请刷新配置"), `update console_settings set email=$1,mfa=$2,smtp=$3,secret=$4,revision=revision+1 where revision=$5`, c.Email, c.MFA, data, c.Secret, c.Revision)
		if e != nil {
			return e
		}
		_, e = tx.ExecContext(r.Context(), "delete from admin_sessions where token_hash<>$1", r.SessionHash)
		return e
	})
}
