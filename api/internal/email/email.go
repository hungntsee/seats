// Package email sends the verification and promotion mails.
//
// Mails are always sent after the database transaction commits, so a slow or
// broken mail server can never roll back a seat.
package email

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hungntsee/seats/api/internal/config"
)

// Message is one outgoing mail. Bodies carry codes, never links.
type Message struct {
	To      string
	Subject string
	Body    string
}

// Sender delivers mail. Tests use Recorder.
type Sender interface {
	Send(ctx context.Context, m Message) error
}

// SMTPSender talks to Mailpit locally and to a real provider in the demo.
type SMTPSender struct {
	cfg config.SMTP
	log *slog.Logger
}

func NewSMTPSender(cfg config.SMTP, log *slog.Logger) *SMTPSender {
	return &SMTPSender{cfg: cfg, log: log}
}

func (s *SMTPSender) Send(ctx context.Context, m Message) error {
	addr := net.JoinHostPort(s.cfg.Host, strconv.Itoa(s.cfg.Port))
	dialer := &net.Dialer{Timeout: 10 * time.Second}

	var conn net.Conn
	var err error
	if s.cfg.TLS == "tls" { // implicit TLS, e.g. port 465
		conn, err = tls.DialWithDialer(dialer, "tcp", addr, &tls.Config{ServerName: s.cfg.Host, MinVersion: tls.VersionTLS12})
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("dial smtp %s: %w", addr, err)
	}
	defer func() { _ = conn.Close() }()
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}

	client, err := smtp.NewClient(conn, s.cfg.Host)
	if err != nil {
		return fmt.Errorf("smtp handshake: %w", err)
	}
	defer func() { _ = client.Quit() }()

	if s.cfg.TLS == "starttls" {
		if err := client.StartTLS(&tls.Config{ServerName: s.cfg.Host, MinVersion: tls.VersionTLS12}); err != nil {
			return fmt.Errorf("starttls: %w", err)
		}
	}
	if s.cfg.User != "" {
		if err := client.Auth(smtp.PlainAuth("", s.cfg.User, s.cfg.Password, s.cfg.Host)); err != nil {
			return fmt.Errorf("smtp auth: %w", err)
		}
	}

	from, err := addressOnly(s.cfg.From)
	if err != nil {
		return err
	}
	if err := client.Mail(from); err != nil {
		return fmt.Errorf("mail from: %w", err)
	}
	if err := client.Rcpt(m.To); err != nil {
		return fmt.Errorf("rcpt to: %w", err)
	}
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("data: %w", err)
	}
	if _, err := w.Write(buildMIME(s.cfg.From, m)); err != nil {
		return fmt.Errorf("write body: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("close body: %w", err)
	}
	return nil
}

// buildMIME writes a plain-text mail. Header values are stripped of CR and LF
// so a crafted name or subject cannot inject extra headers.
func buildMIME(from string, m Message) []byte {
	var b strings.Builder
	b.WriteString("From: " + header(from) + "\r\n")
	b.WriteString("To: " + header(m.To) + "\r\n")
	b.WriteString("Subject: " + header(m.Subject) + "\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=utf-8\r\n")
	b.WriteString("\r\n")
	b.WriteString(strings.ReplaceAll(m.Body, "\n", "\r\n"))
	return []byte(b.String())
}

func header(v string) string {
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(v)
}

// addressOnly turns `Seats <seats@example.com>` into `seats@example.com`.
func addressOnly(v string) (string, error) {
	v = strings.TrimSpace(v)
	if i := strings.LastIndex(v, "<"); i >= 0 {
		j := strings.LastIndex(v, ">")
		if j < i {
			return "", fmt.Errorf("malformed from address %q", v)
		}
		return strings.TrimSpace(v[i+1 : j]), nil
	}
	return v, nil
}

// Recorder keeps mails in memory so tests can read the codes.
type Recorder struct {
	mu       sync.Mutex
	messages []Message
}

func NewRecorder() *Recorder { return &Recorder{} }

func (r *Recorder) Send(_ context.Context, m Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.messages = append(r.messages, m)
	return nil
}

// Messages returns a copy of everything sent so far.
func (r *Recorder) Messages() []Message {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Message, len(r.messages))
	copy(out, r.messages)
	return out
}

// To returns the mails sent to one address.
func (r *Recorder) To(addr string) []Message {
	var out []Message
	for _, m := range r.Messages() {
		if m.To == addr {
			out = append(out, m)
		}
	}
	return out
}

func (r *Recorder) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.messages = nil
}

// Logged wraps a Sender and turns a delivery failure into a log line: the seat
// is already committed, so a failed mail must not fail the request.
type Logged struct {
	Inner Sender
	Log   *slog.Logger
}

func (l Logged) Send(ctx context.Context, m Message) error {
	if err := l.Inner.Send(ctx, m); err != nil {
		l.Log.Error("sending mail failed", "to", m.To, "subject", m.Subject, "error", err)
	}
	return nil
}

// LogSender writes the mail to the log instead of sending it.
//
// It is what runs when no SMTP_HOST is configured: the local demo shows the
// code on screen, so there is nothing to deliver, and a run with no mail
// container should not fail on every signup. The log line keeps the mail
// readable for anyone watching `docker compose logs api`.
type LogSender struct {
	log *slog.Logger
}

func NewLogSender(log *slog.Logger) *LogSender { return &LogSender{log: log} }

func (l *LogSender) Send(_ context.Context, m Message) error {
	l.log.Info("mail not sent, no SMTP_HOST configured",
		"to", m.To, "subject", m.Subject, "body", m.Body)
	return nil
}
