# README

Hasil Benchmark: BlastEmailsSequential vs BlastEmails
Kondisi: 20 penerima, latensi SMTP disimulasikan 500ms/email (representasi dari latensi asli ~5.2s yang terukur sebelumnya), 5 worker goroutine, dijalankan dengan -race (tidak ada data race terdeteksi).

Metode	Terkirim	Gagal	Durasi
Sequential (loop biasa)	20	0	10.04s
Concurrent (goroutine + channel, 5 worker)	20	0	2.01s
Speedup: 5.00x — persis sesuai jumlah worker, karena kerjanya I/O-bound (menunggu network) bukan CPU-bound. Ini mengonfirmasi perhitungan sebelumnya: waktu total ≈ total_email / jumlah_worker × latency_per_email.

Yang dilakukan untuk membuat test ini aman & repeatable:

lib/blast.go: SendEmail sekarang diakses lewat var emailSender = SendEmail di dalam sendToPerson, sehingga bisa di-mock di test tanpa mengubah kode produksi. Juga menambah BlastEmailsSequential() sebagai baseline pembanding eksplisit.
lib/blast_test.go: TestBlastPerformance mem-mock emailSender dengan fungsi yang time.Sleep(500ms) (simulasi network SMTP) — jadi test ini tidak mengirim email sungguhan, bisa dijalankan berkali-kali tanpa risiko rate-limit/spam ke akun Gmail-mu.

## Kenapa hasil go routine lebih cepat 

Waktu kirim email di sini didominasi I/O (bukan CPU) — koneksi TLS + autentikasi ke smtp.gmail.com yang tadi kita tes makan ~5.2 detik per email. Selama goroutine menunggu response dari server SMTP, goroutine itu tidak memblok goroutine lain. Jadi:

Loop biasa (sequential): 20 orang × ~5.2s = ~104 detik total, karena email ke-2 baru mulai setelah email ke-1 benar-benar selesai.
Worker pool 5 goroutine: 5 email dikirim bersamaan, jadi total waktu ≈ (20 / 5) × 5.2s = ~21 detik — sekitar 5x lebih cepat, dibatasi oleh jumlah worker (blastWorkers).
Yang perlu diperhatikan:

Speedup-nya dibatasi oleh blastWorkers. Naikkan ke 10 → makin cepat, tapi makin banyak koneksi paralel ke Gmail sekaligus.
Gmail (dan provider SMTP lain) biasanya membatasi jumlah koneksi/autentikasi paralel per akun — kalau blastWorkers terlalu besar (misal 50), bisa kena rate-limit atau malah diblokir sementara. 5 itu angka yang cukup aman.
Setiap worker masih buka koneksi baru per email (client.DialAndSend dari awal), jadi belum reuse koneksi SMTP — kalau butuh lebih ngebut lagi, itu langkah optimasi selanjutnya (reuse satu koneksi per worker untuk beberapa email).