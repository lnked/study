package auth

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"html/template"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/textproto"
	"time"
)

type loginCopy struct{ Title, Instruction, Expiry, Safety string }

var translations = map[string]loginCopy{
	"ru":    {"Код для входа в study", "Введите этот код на странице входа.", "Код действует 10 минут.", "Никому не сообщайте код. Если вы не запрашивали его, просто проигнорируйте это письмо."},
	"en":    {"Your study sign-in code", "Enter this code on the sign-in page.", "The code expires in 10 minutes.", "Never share this code. If you didn’t request it, you can ignore this email."},
	"es":    {"Tu código de acceso a study", "Introduce este código en la página de inicio de sesión.", "El código caduca en 10 minutos.", "No compartas este código. Si no lo solicitaste, ignora este correo."},
	"pt-BR": {"Seu código de acesso ao study", "Digite este código na página de login.", "O código expira em 10 minutos.", "Não compartilhe este código. Se não o solicitou, ignore este e-mail."},
	"de":    {"Dein Anmeldecode für study", "Gib diesen Code auf der Anmeldeseite ein.", "Der Code ist 10 Minuten gültig.", "Gib den Code niemals weiter. Falls du ihn nicht angefordert hast, kannst du diese E-Mail ignorieren."},
	"fr":    {"Votre code de connexion à study", "Saisissez ce code sur la page de connexion.", "Le code expire dans 10 minutes.", "Ne communiquez ce code à personne. Si vous ne l’avez pas demandé, ignorez cet e-mail."},
	"zh-CN": {"study 登录验证码", "请在登录页面输入以下验证码。", "验证码在 10 分钟内有效。", "请勿将验证码告诉他人。如果您没有申请验证码，请忽略此邮件。"},
}

func WithMailLocale(ctx context.Context, locale string) context.Context {
	if _, ok := translations[locale]; !ok {
		locale = "ru"
	}
	return context.WithValue(ctx, mailLocaleKey{}, locale)
}

//go:embed login.html
var loginHTML string
var loginTemplate = template.Must(template.New("login").Parse(loginHTML))

func loginMessage(ctx context.Context, from, email, code string) ([]byte, error) {
	locale, _ := ctx.Value(mailLocaleKey{}).(string)
	if _, ok := translations[locale]; !ok {
		locale = "ru"
	}
	t := translations[locale]
	var html, msg bytes.Buffer
	if err := loginTemplate.Execute(&html, struct {
		loginCopy
		Locale, Code string
	}{t, locale, code}); err != nil {
		return nil, err
	}
	plain := fmt.Sprintf("%s\r\n\r\n%s\r\n%s\r\n\r\n%s\r\n%s\r\n", t.Title, t.Instruction, code, t.Expiry, t.Safety)
	parts := multipart.NewWriter(&msg)
	fmt.Fprintf(&msg, "Date: %s\r\nFrom: study <%s>\r\nTo: %s\r\nSubject: %s\r\n", time.Now().UTC().Format(time.RFC1123Z), from, email, mime.BEncoding.Encode("UTF-8", t.Title))
	fmt.Fprintf(&msg, "MIME-Version: 1.0\r\nContent-Type: multipart/alternative; boundary=%q\r\n\r\n", parts.Boundary())
	for _, part := range []struct{ kind, body string }{{"text/plain", plain}, {"text/html", html.String()}} {
		w, err := parts.CreatePart(textproto.MIMEHeader{"Content-Type": {part.kind + "; charset=utf-8"}, "Content-Transfer-Encoding": {"quoted-printable"}})
		if err != nil {
			return nil, err
		}
		encoder := quotedprintable.NewWriter(w)
		if _, err = encoder.Write([]byte(part.body)); err != nil {
			return nil, err
		}
		if err = encoder.Close(); err != nil {
			return nil, err
		}
	}
	if err := parts.Close(); err != nil {
		return nil, err
	}
	return msg.Bytes(), nil
}
