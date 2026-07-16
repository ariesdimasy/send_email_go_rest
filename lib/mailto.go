package lib

import (
	"fmt"
	"os"
	"send_email_go_rest/seeds"
	"strings"

	"github.com/wneessen/go-mail"
)

func SendEmail(to_email string, subject string, body string) error {

	sender := os.Getenv("SMTP_USERNAME")
	password := os.Getenv("SMTP_PASSWORD")
	if sender == "" || password == "" {
		return fmt.Errorf("SMTP_USERNAME dan SMTP_PASSWORD harus diset sebagai environment variable")
	}

	// 1. Buat pesan baru
	m := mail.NewMsg()
	if err := m.From(sender); err != nil {
		return fmt.Errorf("gagal set pengirim: %w", err)
	}
	if err := m.To(to_email); err != nil {
		return fmt.Errorf("gagal set penerima: %w", err)
	}

	m.Subject(subject)
	m.SetBodyString(mail.TypeTextHTML, body)

	// Tambahkan attachment jika diperlukan
	// m.AttachFile("/path/to/file.pdf")

	// 2. Konfigurasi Client SMTP
	client, err := mail.NewClient("smtp.gmail.com",
		mail.WithPort(587),
		mail.WithSMTPAuth(mail.SMTPAuthPlain),
		mail.WithUsername(sender),
		mail.WithPassword(password),
	)
	if err != nil {
		return fmt.Errorf("gagal membuat client SMTP: %w", err)
	}

	// 3. Kirim Email
	if err := client.DialAndSend(m); err != nil {
		return fmt.Errorf("gagal mengirim email: %w", err)
	}

	return nil
}

// SendEmailToAddress mengirim email ke satu alamat. Kalau alamat tersebut
// ditemukan di seed data (lib.Seed), data (nama, title) dipakai untuk personalisasi.
func SendEmailToAddress(toEmail string) error {
	for _, p := range seeds.GetPeople() {
		if strings.EqualFold(p.Email, toEmail) {
			return sendToPerson(p)
		}
	}

	body, err := RenderTemplate(templateFilePath, EmailData{
		Nama:  "Pengguna",
		Email: toEmail,
		Title: "-",
	})
	if err != nil {
		return fmt.Errorf("gagal render template untuk %s: %w", toEmail, err)
	}

	return SendEmail(toEmail, blastSubject, body)
}
