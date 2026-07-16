package lib

import (
	"log"

	"github.com/robfig/cron/v3"
)

// StartScheduler menjalankan BlastEmails setiap hari jam 09:00 di background.
func StartScheduler() *cron.Cron {
	c := cron.New()

	_, err := c.AddFunc("0 9 * * *", func() {
		log.Println("[scheduler] menjalankan blast email terjadwal")
		if _, _, err := BlastEmails(); err != nil {
			log.Printf("[scheduler] blast gagal: %v", err)
		}
	})
	if err != nil {
		log.Fatalf("gagal mendaftarkan scheduler: %v", err)
	}

	c.Start()
	log.Println("[scheduler] aktif, blast terjadwal setiap hari jam 09:00")

	return c
}
