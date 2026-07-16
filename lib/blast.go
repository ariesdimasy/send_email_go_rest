package lib

import (
	"fmt"
	"log"
	"sync"

	"send_email_go_rest/models"
	"send_email_go_rest/seeds"
)

const (
	templateFilePath = "source/mail.html"
	blastSubject     = "Halo dari Golang!"
	blastWorkers     = 5
)

// emailSender dibuat sebagai var (bukan panggilan langsung ke SendEmail)
// supaya bisa di-mock di test tanpa menyentuh SMTP sungguhan.
var emailSender = SendEmail

func sendToPerson(p models.Person) error {
	body, err := RenderTemplate(templateFilePath, EmailData{
		Nama:  p.Nama,
		Email: p.Email,
		Title: p.Title,
	})
	if err != nil {
		return fmt.Errorf("gagal render template untuk %s: %w", p.Email, err)
	}

	if err := emailSender(p.Email, blastSubject, body); err != nil {
		return fmt.Errorf("gagal mengirim email ke %s: %w", p.Email, err)
	}

	return nil
}

// BlastEmailsSequential mengirim email ke semua orang satu per satu (tanpa
// goroutine/channel). Dipakai sebagai baseline pembanding terhadap BlastEmails.
func BlastEmailsSequential() (sent int, failed int) {
	for _, p := range seeds.GetPeople() {
		if err := sendToPerson(p); err != nil {
			log.Printf("[blast-sequential] %v", err)
			failed++
			continue
		}
		sent++
	}
	return sent, failed
}

type blastResult struct {
	email string
	err   error
}

// BlastEmails mengirim email ke semua orang di seed data secara konkuren.
// Sejumlah blastWorkers goroutine mengambil pekerjaan dari channel jobs,
// lalu melaporkan hasilnya lewat channel results.
func BlastEmails() (sent int, failed int, err error) {
	people := seeds.GetPeople()

	jobs := make(chan models.Person)
	results := make(chan blastResult)

	var wg sync.WaitGroup
	for i := 0; i < blastWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for p := range jobs {
				results <- blastResult{email: p.Email, err: sendToPerson(p)}
			}
		}()
	}

	go func() {
		for _, p := range people {
			jobs <- p
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	for r := range results {
		if r.err != nil {
			log.Printf("[blast] %v", r.err)
			failed++
			continue
		}
		sent++
	}

	log.Printf("[blast] selesai: %d terkirim, %d gagal dari %d penerima", sent, failed, len(people))
	return sent, failed, nil
}
