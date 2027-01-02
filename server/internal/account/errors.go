package account

import (
	p "sakura/server/internal/platform"
)

var (
	errCredentials = p.Failure{Status: 401, Msg: "用户名、邮箱或密码错误"}
	errMailBusy    = p.Failure{Status: 503, Msg: "邮件服务繁忙，请稍后再试"}
)
