# ADR-001: Adopsi Outbox Pattern untuk Publikasi Event

**Status:** Accepted

## Context

Service `transfer` perlu memberi tahu service lain setiap kali terjadi perubahan data pada tabel `transfers`.

Pendekatan sederhana adalah menggunakan sistem "dual-write":

1.  `UPDATE transfers SET status = 'ACCEPTED' ...`
2.  `COMMIT` transaksi.
3.  Memanggil Kafka untuk mengirim `TransferAcceptedEvent`. (Publish)

**Masalah:** Ada jeda kritis antara langkah `COMMIT` dan langkah `Publish`. Jika service mengalami crash tepat setelah `COMMIT` tetapi sebelum `PUBLISH`, data yang tercatat akan tidak konsisten. Database akan menampilkan status `ACCEPTED`, tetapi sistem eksternal tidak tahu tentang perubahan ini.

Diperlukan cara untuk menjamin bahwa setiap perubahan status yang berhasil di-commit ke database pasti akan dipublikasikan sebagai event pada Kafka.

## Decision

Kami akan mengadopsi **Outbox Pattern** untuk semua event publish yang berasal dari perubahan data.

### Implementasi

1.  Sebuah tabel `transfer_outbox` akan dibuat di dalam database yang sama dengan tabel `transfers`.
2.  Setiap kali ada perubahan pada tabel `transfers`, sebuah *event record* akan di-`INSERT` ke tabel `transfer_outbox`.
3.  Operasi ini (misalnya, `UPDATE transfers` dan `INSERT transfer_outbox`) akan dijalankan dalam **satu transaksi database**.
4.  Sebuah proses **Message Relay (Publisher)** yang berjalan terpisah akan bertanggung jawab memantau tabel `transfer_outbox` (mencari baris dengan `published = false`).
5.  Publisher ini akan membaca event, mempublikasikannya ke Kafka, dan kemudian menandai event tersebut sebagai `published = true` di tabel `transfer_outbox`.

## Consequences

### Positif

* **Konsistensi Data Terjamin:** Masalah *dual-write* akan hilang. Perubahan data dan publikasi event kini akan selalu sinkron. Keduanya berhasil (commit), atau keduanya gagal (rollback).
* **Reliabilitas Tinggi:** Jika message broker (Kafka) sedang down atau service publisher crash, tidak ada event yang hilang. Event tersebut tetap tersimpan di tabel `transfer_outbox` (`published = false`) dan akan dikirim ulang oleh Publisher saat sistem kembali berjalan.
* **Pemisahan Tanggung Jawab:** Logika bisnis inti tidak perlu tahu detail tentang koneksi atau cara kerja Kafka. Tanggung jawabnya selesai setelah melakukan `COMMIT` transaksi database.

### Negatif

* **Kompleksitas Tambahan:** Memerlukan penambahan tabel `transfer_outbox` dan pengembangan serta pemeliharaan service *Message Relay* (Publisher) yang terpisah.
* **Latensi:** Event tidak lagi *real-time*. Akan ada sedikit keterlambatan (biasanya dalam milidetik atau detik, tergantung interval polling) antara saat transaksi di-`COMMIT` dan saat Publisher berhasil mengirimkan event tersebut ke Kafka.

## Alternatif yang Dipertimbangkan

### Dual-Write (Pendekatan Awal)

* **Deskripsi:** Melakukan `COMMIT` ke database, lalu langsung memanggil Kafka dalam kode aplikasi.
* **Alasan Ditolak:** Tidak reliabel. Seperti yang dijelaskan di bagian Konteks, pendekatan ini rentan terhadap kegagalan sistem antara dua operasi, yang dapat menyebabkan inkonsistensi data permanen.