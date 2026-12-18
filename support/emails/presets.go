package emails

import "strings"

type SmtpPreset struct {
	SmtpHost   *string `json:"smtp_host"`
	SmtpPort   *int    `json:"smtp_port"`
	SmtpSecure bool    `json:"smtp_secure"`
	SmtpUser   *string `json:"smtp_user"`
}

type server struct {
	host   string
	port   int
	secure bool
}

var (
	seznam  = server{"smtp.seznam.cz", 465, true}
	google  = server{"smtp.gmail.com", 465, true}
	centrum = server{"smtp.centrum.cz", 465, true}
	icloud  = server{"smtp.mail.me.com", 587, false}
)

var serversByDomain = map[string]server{
	"seznam.cz": seznam, "email.cz": seznam, "post.cz": seznam, "spoluzaci.cz": seznam, "firmy.cz": seznam,
	"gmail.com": google, "googlemail.com": google,
	"centrum.cz": centrum, "atlas.cz": centrum, "volny.cz": centrum,
	"icloud.com": icloud, "me.com": icloud,
}

func PresetFor(email string) SmtpPreset {
	address := strings.ToLower(strings.TrimSpace(email))
	at := strings.LastIndex(address, "@")
	if at < 0 || at == len(address)-1 {
		return SmtpPreset{SmtpSecure: true}
	}
	domain := address[at+1:]
	s, known := serversByDomain[domain]
	if !known {
		s = server{"smtp." + domain, 465, true}
	}
	return SmtpPreset{SmtpHost: &s.host, SmtpPort: &s.port, SmtpSecure: s.secure, SmtpUser: &address}
}
