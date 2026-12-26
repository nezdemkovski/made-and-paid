package smtptest

import (
	"bufio"
	"crypto/tls"
	"encoding/base64"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
)

type Message struct {
	From string
	To   []string
	Data string
}

type Server struct {
	Host string
	Port int

	listener          net.Listener
	startTLS          *tls.Config
	mu                sync.Mutex
	password          string
	messages          []Message
	refusals          int
	rejectedRecipient string
	disconnect        bool
	acknowledge       bool
}

func Start(t testing.TB, password string) *Server {
	t.Helper()
	return start(t, password, 0, nil, false)
}

func StartSecure(t testing.TB, password string, port int, cert tls.Certificate, implicit bool) *Server {
	t.Helper()
	return start(t, password, port, &tls.Config{Certificates: []tls.Certificate{cert}}, implicit)
}

func start(t testing.TB, password string, port int, config *tls.Config, implicit bool) *Server {
	t.Helper()
	listener, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		t.Fatal(err)
	}
	if implicit {
		listener = tls.NewListener(listener, config)
		config = nil
	}
	s := &Server{startTLS: config, Host: "127.0.0.1", Port: listener.Addr().(*net.TCPAddr).Port, listener: listener, password: password}
	t.Cleanup(func() { listener.Close() })
	go s.serve()
	return s
}

func (s *Server) SetPassword(password string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.password = password
}

func (s *Server) RejectRecipient(address string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rejectedRecipient = address
}

func (s *Server) Refuse(messages int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refusals = messages
}

func (s *Server) DisconnectAfterData(acknowledge bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.disconnect = true
	s.acknowledge = acknowledge
}

func (s *Server) Messages() []Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Message(nil), s.messages...)
}

func (s *Server) serve() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return
		}
		go s.session(conn)
	}
}

func (s *Server) session(conn net.Conn) {
	defer conn.Close()
	r, w := bufio.NewReader(conn), bufio.NewWriter(conn)
	reply := func(lines ...string) {
		for _, l := range lines {
			w.WriteString(l + "\r\n")
		}
		w.Flush()
	}
	reply("220 smtptest ready")
	var current Message
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		verb := strings.ToUpper(strings.SplitN(line, " ", 2)[0])
		switch verb {
		case "EHLO", "HELO":
			if _, secure := conn.(*tls.Conn); s.startTLS != nil && !secure {
				reply("250-smtptest", "250 STARTTLS")
				continue
			}
			reply("250-smtptest", "250 AUTH PLAIN")
		case "STARTTLS":
			if s.startTLS == nil {
				reply("502 Not available")
				continue
			}
			reply("220 Ready")
			conn = tls.Server(conn, s.startTLS)
			r.Reset(conn)
			w.Reset(conn)
		case "AUTH":
			if _, secure := conn.(*tls.Conn); s.startTLS != nil && !secure {
				reply("530 Must issue STARTTLS first")
				continue
			}
			reply(s.authenticate(line))
		case "MAIL":
			current = Message{From: between(line)}
			reply("250 OK")
		case "RCPT":
			address := between(line)
			s.mu.Lock()
			rejected := address == s.rejectedRecipient
			s.mu.Unlock()
			if rejected {
				reply("550 5.1.1 Mailbox unavailable: " + address)
				continue
			}
			current.To = append(current.To, address)
			reply("250 OK")
		case "DATA":
			reply("354 go ahead")
			var data strings.Builder
			for {
				l, err := r.ReadString('\n')
				if err != nil {
					return
				}
				if l == ".\r\n" {
					break
				}
				data.WriteString(strings.TrimPrefix(l, "."))
			}
			current.Data = data.String()
			s.mu.Lock()
			disconnect, acknowledge := s.disconnect, s.acknowledge
			refused := s.refusals > 0
			if refused {
				s.refusals--
			} else {
				s.messages = append(s.messages, current)
			}
			s.mu.Unlock()
			if refused {
				reply("451 4.3.0 try again later")
				continue
			}
			if disconnect && !acknowledge {
				return
			}
			reply("250 queued")
			if disconnect {
				return
			}
		case "QUIT":
			reply("221 bye")
			return
		default:
			reply("250 OK")
		}
	}
}

func (s *Server) authenticate(line string) string {
	fields := strings.Fields(line)
	if len(fields) < 3 {
		return "535 5.7.8 authentication failed"
	}
	raw, err := base64.StdEncoding.DecodeString(fields[2])
	parts := strings.Split(string(raw), "\x00")
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil || len(parts) != 3 || parts[2] != s.password {
		return "535 5.7.8 authentication failed"
	}
	return "235 2.7.0 accepted"
}

func between(line string) string {
	start, end := strings.Index(line, "<"), strings.LastIndex(line, ">")
	if start < 0 || end < start {
		return ""
	}
	return line[start+1 : end]
}
