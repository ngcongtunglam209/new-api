package common

import (
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"html"
	"mime/quotedprintable"
	"net/mail"
	"net/smtp"
	"regexp"
	"slices"
	"strings"
	"time"
)

// EmailFooter is admin-entered plain text (support contacts) shown under every mail.
var EmailFooter = ""

// emailAccent is the web theme's blue at a depth that keeps white button text at
// 4.5:1; the lighter web primary is too pale for that.
const emailAccent = "#0e72bc"

// EmailCode renders a one-time code as the focal block of a mail body.
func EmailCode(code string) string {
	return fmt.Sprintf(`<p style="margin:24px 0;padding:16px;background:#eef6fc;border:1px solid #cfe3f3;border-radius:8px;text-align:center;font-family:Consolas,'Courier New',monospace;font-size:30px;letter-spacing:6px;color:#0b5c97"><strong>%s</strong></p>`,
		html.EscapeString(code))
}

// EmailButton renders a link as a table-based button, which Outlook also draws.
func EmailButton(label string, href string) string {
	return fmt.Sprintf(`<table role="presentation" cellpadding="0" cellspacing="0" style="margin:24px auto"><tr><td align="center" bgcolor="%s" style="border-radius:6px">`+
		`<a href="%s" target="_blank" style="display:inline-block;padding:12px 28px;font-family:Arial,Helvetica,sans-serif;font-size:16px;font-weight:700;line-height:20px;color:#ffffff;text-decoration:none;border-radius:6px">%s</a>`+
		`</td></tr></table>`,
		emailAccent, html.EscapeString(href), html.EscapeString(label))
}

// EmailNote renders secondary HTML (validity, fallbacks, advice) under the main content.
func EmailNote(content string) string {
	return fmt.Sprintf(`<p style="margin:16px 0 0;font-size:13px;line-height:1.5;color:#6b7280;word-break:break-word">%s</p>`, content)
}

var (
	emailLinkPattern  = regexp.MustCompile(`(?is)<a\s[^>]*href=["']([^"']*)["'][^>]*>(.*?)</a>`)
	emailBreakPattern = regexp.MustCompile(`(?i)<br\s*/?>`)
	emailBlockPattern = regexp.MustCompile(`(?i)</(p|tr|table|div)>`)
	emailTagPattern   = regexp.MustCompile(`<[^>]*>`)
)

// emailPlainText derives the text/plain alternative from an HTML body fragment.
func emailPlainText(subject string, content string) string {
	text := emailLinkPattern.ReplaceAllStringFunc(content, func(anchor string) string {
		match := emailLinkPattern.FindStringSubmatch(anchor)
		label := strings.TrimSpace(emailTagPattern.ReplaceAllString(match[2], ""))
		if label == "" || html.UnescapeString(label) == html.UnescapeString(match[1]) {
			return match[1]
		}
		return label + ": " + match[1]
	})
	text = emailBreakPattern.ReplaceAllString(text, "\n")
	text = emailBlockPattern.ReplaceAllString(text, "\n\n")
	text = html.UnescapeString(emailTagPattern.ReplaceAllString(text, ""))
	lines := []string{subject, ""}
	for line := range strings.SplitSeq(text+"\n\n"+strings.TrimSpace(EmailFooter)+"\n© "+SystemName, "\n") {
		line = strings.TrimSpace(line)
		if line == "" && lines[len(lines)-1] == "" {
			continue
		}
		lines = append(lines, line)
	}
	return strings.TrimSpace(strings.Join(lines, "\n")) + "\n"
}

func generateMessageID() (string, error) {
	split := strings.Split(SMTPFrom, "@")
	if len(split) < 2 {
		return "", fmt.Errorf("invalid SMTP account")
	}
	domain := strings.Split(SMTPFrom, "@")[1]
	return fmt.Sprintf("<%d.%s@%s>", time.Now().UnixNano(), GetRandomString(12), domain), nil
}

func shouldUseSMTPLoginAuth() bool {
	if SMTPForceAuthLogin {
		return true
	}
	return isOutlookServer(SMTPAccount) || slices.Contains(EmailLoginAuthServerList, SMTPServer)
}

func getSMTPAuth() smtp.Auth {
	return AutoSMTPAuth(SMTPAccount, SMTPToken)
}

func shouldAuthenticateSMTP() bool {
	return SMTPAccount != "" && SMTPToken != ""
}

func smtpTLSConfig() *tls.Config {
	return &tls.Config{
		ServerName:         SMTPServer,
		InsecureSkipVerify: SMTPInsecureSkipVerify, // #nosec G402 -- admin-controlled SMTP compatibility option.
	}
}

func newSMTPClient(addr string) (*smtp.Client, error) {
	if SMTPSSLEnabled || (SMTPPort == 465 && !SMTPStartTLSEnabled) {
		conn, err := tls.Dial("tcp", addr, smtpTLSConfig())
		if err != nil {
			return nil, err
		}
		client, err := smtp.NewClient(conn, SMTPServer)
		if err != nil {
			_ = conn.Close()
			return nil, err
		}
		return client, nil
	}

	client, err := smtp.Dial(addr)
	if err != nil {
		return nil, err
	}

	if SMTPStartTLSEnabled {
		startTLSSupported, _ := client.Extension("STARTTLS")
		if !startTLSSupported {
			_ = client.Close()
			return nil, fmt.Errorf("SMTP server does not support STARTTLS")
		}
		if err := client.StartTLS(smtpTLSConfig()); err != nil {
			_ = client.Close()
			return nil, err
		}
	}

	return client, nil
}

// renderEmailLayout wraps an HTML body fragment in the shared mail frame.
// Styles are inline because Gmail and Outlook drop <style> blocks.
func renderEmailLayout(subject string, content string) string {
	header := fmt.Sprintf(`<div style="font-family:Arial,Helvetica,sans-serif;font-size:22px;font-weight:700;color:#111827">%s</div>`, html.EscapeString(SystemName))
	// A relative logo path cannot load inside a mail client.
	if strings.HasPrefix(Logo, "https://") || strings.HasPrefix(Logo, "http://") {
		header = fmt.Sprintf(`<img src="%s" alt="%s" height="48" style="height:48px;max-width:240px;border:0">`, html.EscapeString(Logo), html.EscapeString(SystemName))
	}
	footer := ""
	if trimmed := strings.TrimSpace(EmailFooter); trimmed != "" {
		footer = strings.ReplaceAll(html.EscapeString(trimmed), "\n", "<br>") + "<br>"
	}
	return fmt.Sprintf(`<!DOCTYPE html><html><head><meta charset="UTF-8"><meta name="viewport" content="width=device-width,initial-scale=1"></head>`+
		`<body style="margin:0;padding:0;background:#f3f4f6">`+
		`<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="background:#f3f4f6"><tr><td align="center" style="padding:32px 16px">`+
		`<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="max-width:600px;background:#ffffff;border:1px solid #e5e7eb;border-radius:8px">`+
		`<tr><td align="center" style="padding:32px 32px 0">%s</td></tr>`+
		`<tr><td align="center" style="padding:24px 32px 0;font-family:Arial,Helvetica,sans-serif;font-size:20px;line-height:1.3;font-weight:700;color:#111827">%s</td></tr>`+
		`<tr><td style="padding:12px 32px 32px;font-family:Arial,Helvetica,sans-serif;font-size:15px;line-height:1.6;color:#374151">%s</td></tr>`+
		`</table>`+
		`<p style="margin:16px 0 0;max-width:600px;font-family:Arial,Helvetica,sans-serif;font-size:12px;line-height:1.6;color:#4b5563">%s&copy; %s</p>`+
		`</td></tr></table></body></html>`,
		header, html.EscapeString(subject), content, footer, html.EscapeString(SystemName))
}

func SendEmail(subject string, receiver string, content string) error {
	text := emailPlainText(subject, content)
	content = renderEmailLayout(subject, content)
	OptionMapRWMutex.RLock()
	provider := OptionMap["EmailProvider"]
	resendKey := OptionMap["ResendApiKey"]
	resendFrom := OptionMap["ResendFrom"]
	OptionMapRWMutex.RUnlock()
	// One selector controls delivery. Never fall back to a second provider:
	// a failed response does not prove that the first provider did not send.
	switch provider {
	case "resend":
		return sendResendEmail(resendKey, resendFrom, subject, receiver, content, text)
	case "", "smtp": // Preserve existing installations without a selector.
	default:
		return NewMessage("Email sending method must be SMTP or Resend")
	}
	if SMTPFrom == "" { // for compatibility
		SMTPFrom = SMTPAccount
	}
	id, err2 := generateMessageID()
	if err2 != nil {
		return err2
	}
	if SMTPServer == "" && SMTPAccount == "" {
		return NewMessage("SMTP server is not configured")
	}
	encodedSubject := fmt.Sprintf("=?UTF-8?B?%s?=", base64.StdEncoding.EncodeToString([]byte(subject)))
	boundary := "alt-" + GetRandomString(24)
	var message strings.Builder
	fmt.Fprintf(&message, "To: %s\r\n"+
		"From: %s\r\n"+
		"Subject: %s\r\n"+
		"Date: %s\r\n"+
		"Message-ID: %s\r\n"+ // 添加 Message-ID 头
		"MIME-Version: 1.0\r\n"+
		"Content-Type: multipart/alternative; boundary=\"%s\"\r\n",
		receiver, (&mail.Address{Name: SystemName, Address: SMTPFrom}).String(), encodedSubject, time.Now().Format(time.RFC1123Z), id, boundary)
	// Quoted-printable keeps every line under SMTP's 998-byte limit.
	for _, part := range []struct{ contentType, body string }{{"text/plain", text}, {"text/html", content}} {
		fmt.Fprintf(&message, "\r\n--%s\r\nContent-Type: %s; charset=UTF-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n", boundary, part.contentType)
		writer := quotedprintable.NewWriter(&message)
		_, _ = writer.Write([]byte(part.body))
		_ = writer.Close()
	}
	fmt.Fprintf(&message, "\r\n--%s--\r\n", boundary)
	auth := getSMTPAuth()
	addr := fmt.Sprintf("%s:%d", SMTPServer, SMTPPort)
	to := strings.Split(receiver, ";")
	var err error
	client, err := newSMTPClient(addr)
	if err != nil {
		return err
	}
	defer client.Close()
	if shouldAuthenticateSMTP() {
		if err = client.Auth(auth); err != nil {
			return err
		}
	}
	if err = client.Mail(SMTPFrom); err != nil {
		return err
	}
	for _, receiver := range to {
		if err = client.Rcpt(receiver); err != nil {
			return err
		}
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	_, err = w.Write([]byte(message.String()))
	if err != nil {
		return err
	}
	err = w.Close()
	if err != nil {
		return err
	}
	err = client.Quit()
	if err != nil {
		SysError(LogText("failed to send email to %s: %v", receiver, err))
	}
	return err
}
