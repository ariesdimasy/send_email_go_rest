package lib

import (
	"os"
	"testing"
	"time"
)

// simulatedSMTPLatency meniru waktu koneksi+auth ke smtp.gmail.com yang
// terukur sebelumnya (~5.2s per email), diperkecil ke 500ms agar test
// tetap cepat tapi rasio speedup-nya tetap representatif.
const simulatedSMTPLatency = 500 * time.Millisecond

func fakeSlowSender(_ string, _ string, _ string) error {
	time.Sleep(simulatedSMTPLatency)
	return nil
}

// TestBlastPerformance membandingkan BlastEmailsSequential (loop biasa)
// dengan BlastEmails (goroutine + channel), tanpa menyentuh SMTP sungguhan.
func TestBlastPerformance(t *testing.T) {
	// RenderTemplate memakai path relatif ke root project ("source/mail.html"),
	// tapi `go test` menjalankan test dengan cwd di folder package ini.
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("gagal ambil working directory: %v", err)
	}
	if err := os.Chdir(".."); err != nil {
		t.Fatalf("gagal chdir ke root project: %v", err)
	}
	defer os.Chdir(wd)

	original := emailSender
	emailSender = fakeSlowSender
	defer func() { emailSender = original }()

	seqStart := time.Now()
	seqSent, seqFailed := BlastEmailsSequential()
	seqDuration := time.Since(seqStart)

	concStart := time.Now()
	concSent, concFailed, err := BlastEmails()
	concDuration := time.Since(concStart)
	if err != nil {
		t.Fatalf("BlastEmails error: %v", err)
	}

	speedup := float64(seqDuration) / float64(concDuration)

	t.Logf("=== HASIL BENCHMARK (latency simulasi %v/email, %d workers) ===", simulatedSMTPLatency, blastWorkers)
	t.Logf("Sequential : %d terkirim, %d gagal, durasi %v", seqSent, seqFailed, seqDuration)
	t.Logf("Concurrent : %d terkirim, %d gagal, durasi %v", concSent, concFailed, concDuration)
	t.Logf("Speedup    : %.2fx", speedup)

	if concDuration >= seqDuration {
		t.Errorf("versi concurrent seharusnya lebih cepat, tapi durasi %v >= %v", concDuration, seqDuration)
	}
}
