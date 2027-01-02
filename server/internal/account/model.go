package account

import (
	delivery "sakura/server/internal/mail"
)

type credentials struct {
	Proof
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
}

type registration struct {
	Proof
	Name     string `json:"login_name"`
	Password string `json:"password"`
	Email    string `json:"email"`
	Code     string `json:"email_code"`
	Level    string `json:"target_level"`
}

type Proof struct {
	ID     string `json:"captcha_id"`
	Answer string `json:"captcha_answer"`
}

type sendRequest struct {
	Proof
	Email   string `json:"email"`
	Purpose string `json:"purpose"`
}

type changeRequest struct {
	Password, SMTPPassword, Recipient, Email, Code string
	Mail                                           delivery.Config
	MFA                                            bool
	Revision                                       int64
}
