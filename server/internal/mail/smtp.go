// Package mail submits transactional mail only after authenticated, verified STARTTLS.
package mail

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type SMTP struct{ serverName, addr, user, password, from, name string }

func (c Config) Client(pass string) (*SMTP, error) {
	host, user, from, port := c.Host, c.Username, c.From, c.Port
	if c.Name == "" {
		c.Name = "Sakura"
	}
	if strings.ContainsAny(c.Name, "\r\n") {
		return nil, errors.New("发件人名称无效")
	}
	if port == "" {
		port = "587"
	}
	if from == "" {
		from = user
	}
	a, e := mail.ParseAddress(from)
	n, err := strconv.Atoi(port)
	if host == "" || user == "" || pass == "" || e != nil || a.Address != from || err != nil || n < 1 || n > 65535 || strings.ContainsAny(host+user+from, "\r\n ") {
		return nil, fmt.Errorf("请检查 SMTP_HOST、SMTP_PORT、SMTP_USERNAME、SMTP_PASSWORD 和 SMTP_FROM")
	}
	// SMTP_HOST controls TCP routing. TLS and AUTH use the verified server identity.
	serverName := strings.TrimSpace(c.ServerName)
	if serverName == "" {
		serverName = host
	}
	if strings.ContainsAny(serverName, "/ \t\r\n@") || (strings.Contains(serverName, ":") && net.ParseIP(serverName) == nil) {
		return nil, fmt.Errorf("SMTP_TLS_SERVER_NAME 应仅填写证书主机名，不含协议和端口")
	}
	return &SMTP{serverName: serverName, addr: net.JoinHostPort(host, port), user: user, password: pass, from: from, name: c.Name}, nil
}
func (s *SMTP) Send(to, action, code string) error {
	conn, e := net.DialTimeout("tcp", s.addr, 5*time.Second)
	if e != nil {
		return s.failure("connect", e)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(15 * time.Second))
	c, e := smtp.NewClient(conn, s.serverName)
	if e != nil {
		return s.failure("greeting", e)
	}
	defer c.Close()
	if e = c.Hello("localhost"); e != nil {
		return s.failure("EHLO", e)
	}
	if e = c.StartTLS(&tls.Config{ServerName: s.serverName, MinVersion: tls.VersionTLS12}); e != nil {
		return s.failure("STARTTLS", e)
	}
	if e = c.Auth(smtp.PlainAuth("", s.user, s.password, s.serverName)); e != nil {
		return s.failure("AUTH", e)
	}
	if e = c.Mail(s.from); e != nil {
		return s.failure("MAIL_FROM", e)
	}
	if e = c.Rcpt(to); e != nil {
		return s.failure("RCPT_TO", e)
	}
	w, e := c.Data()
	if e != nil {
		return s.failure("DATA", e)
	}
	_, e = fmt.Fprintf(w, "From: %s <%s>\r\nTo: %s\r\nDate: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n你的 Sakura %s验证码为 %s，5 分钟内有效。\r\n请勿与他人分享。如非本人操作，请忽略此邮件。\r\n", mime.BEncoding.Encode("UTF-8", s.name), s.from, to, time.Now().Format(time.RFC1123Z), mime.BEncoding.Encode("UTF-8", "Sakura · "+action+"验证码"), action, code)
	if e != nil {
		return s.failure("body", e)
	}
	if e = w.Close(); e != nil {
		return s.failure("submit", e)
	}
	_ = c.Quit()
	return nil
}

var enhancedStatus = regexp.MustCompile("^[245][.][0-9]{1,3}[.][0-9]{1,3}([[:space:]]|$)")

// SMTP servers may echo recipient addresses or authentication data. Only log
// structured status codes and local diagnostic labels, never raw replies.
func (s *SMTP) failure(stage string, err error) error {
	var reply *textproto.Error
	var dns *net.DNSError
	var network net.Error
	var host x509.HostnameError
	var trust x509.UnknownAuthorityError
	var invalid x509.CertificateInvalidError
	var record tls.RecordHeaderError
	var proto textproto.ProtocolError
	reason := fmt.Sprintf("unclassified (%T)", err)
	switch {
	case errors.As(err, &reply):
		reason = fmt.Sprintf("smtp=%d", reply.Code)
		if code := strings.TrimSpace(enhancedStatus.FindString(reply.Msg)); code != "" {
			reason += " enhanced=" + code
		}
		switch reply.Code {
		case 535:
			reason += " authentication rejected"
		case 530:
			reason += " authentication or STARTTLS required"
		case 454:
			reason += " temporary TLS or authentication failure"
		case 550, 553, 554:
			reason += " address or policy rejection"
		case 421:
			reason += " service unavailable"
		}
	case errors.As(err, &host):
		reason = "TLS certificate hostname mismatch"
	case errors.As(err, &trust):
		reason = "TLS certificate authority not trusted"
	case errors.As(err, &invalid):
		reason = fmt.Sprintf("invalid TLS certificate (reason=%d)", invalid.Reason)
		if invalid.Reason == x509.Expired {
			reason = "TLS certificate expired or not yet valid"
		}
	case errors.As(err, &record):
		reason = "invalid TLS record"
	case errors.As(err, &dns):
		reason = "DNS lookup failed"
	case errors.Is(err, io.EOF):
		reason = "EOF (peer closed connection)"
	case errors.Is(err, io.ErrUnexpectedEOF):
		reason = "unexpected EOF"
	case errors.Is(err, syscall.ECONNREFUSED):
		reason = "connection refused"
	case errors.Is(err, syscall.ECONNRESET):
		reason = "connection reset by peer"
	case errors.Is(err, syscall.ENETUNREACH):
		reason = "network unreachable"
	case errors.As(err, &network) && network.Timeout():
		reason = "timeout"
	case errors.As(err, &proto):
		reason = "invalid SMTP response"
	default:
		switch err.Error() {
		case "unencrypted connection", "wrong host name", "unexpected server challenge", "smtp: A line must not contain CR or LF", "tls: first record does not look like a TLS handshake", "tls: server selected unsupported protocol version":
			reason = err.Error()
		}
	}
	return fmt.Errorf("server=%q tls_name=%q stage=%s reason=%s", s.addr, s.serverName, stage, reason)
}
