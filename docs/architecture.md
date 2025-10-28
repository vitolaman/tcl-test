**Dokumen Perencanaan Arsitektur \- Cold Storage WMS**

1. Context & Service Boundaries  
* External Actor:  
  * Warehouse Operator & Warehouse Supervisor: Pengguna yang berinteraksi dengan sistem melalui aplikasi Front-end.  
  * Temperature Sensors: Perangkat IoT yang menyediakan data suhu secara real-time.  
* Komponen WMS:  
  * Frontend App (React): Aplikasi yang digunakan oleh Operator dan Supervisor untuk melakukan tugas mereka (misal: transfer, memantau alert).  
  * API Gateway: Entrypoint untuk Frontend App. Bertanggung jawab atas routing, otentikasi (validasi JWT), otorisasi (RBAC), rate limiting, dan agregasi API.  
  * Transfer Service (Go): write-model.  
    * Domain: Mengelola proses pemindahan palet.  
    * Alur: Menerima request dari API Gateway, mencatat transaksi ke DB transfer, dan mempublikasi event ke Message Broker.  
  * Inventory Service (Go): read-model.  
    * Domain: Menyediakan data dari Stock On Hand (SOH).  
    * Alur: Menerima event dari Message Broker untuk memperbarui data di DB inventory. Menerima request dari API Gateway untuk menampilkan data.  
  * Temperature Service (Go): ingest dan alerting.  
    * Domain: Menerima data telemetri dan mengevaluasi deviasi suhu.  
    * Alur: Menerima data langsung dari sensor, menyimpan data ke DB temperature. Menerima request dari API Gateway untuk menampilkan data.  
* Infrastruktur:  
  * Message Broker (RabbitMQ): Service komunikasi antar service.  
  * Database: Setiap service menggunakan database terpisah.

```mermaid
flowchart TB
  subgraph subGraph0["External Actors"]
        OP["Warehouse Operator"]
        SV["Warehouse Supervisor"]
        SENSOR["Temperature Sensors"]
  end

  subgraph subGraph1["Core Services"]
        TS["Transfer Service"]
        IS["Inventory Service"]
        TEMP["Temperature Service"]
  end

  subgraph Infrastructure["Infrastructure"]
        MSG["Message Broker<br>NATS/RabbitMQ"]
        DB1[("Transfer DB")]
        DB2[("Inventory DB")]
        DB3[("Temperature DB")]
  end

  subgraph subGraph3["Cold Storage WMS"]
        FE["Frontend App"]
        GW["API Gateway"]
        subGraph1
        Infrastructure
  end

  OP --> FE
  SV --> FE
  FE --> GW
  GW --> TS & IS & TEMP
  TS --> MSG & DB1
  MSG --> IS & TEMP
  IS --> DB2
  TEMP --> DB3
  SENSOR --> TEMP
```


  

2. API Contract  
   Transfer Service:  
     
   POST /transfers  
   Content-Type: application/json  
   Authorization: Bearer {jwt\_token}  
   Idempotency-Key: {uuid}  
     
   Request:  
   {  
     "pallet\_id": "PLT-12345",  
     "from\_location": "RACK-A-01-02",  
     "to\_location": "RACK-B-03-01"  
   }  
     
   Response 201:  
   {  
     "transfer\_id": "TRF-2025-001234",  
     "status": "REQUESTED",  
     "pallet\_id": "PLT-12345",  
     "from\_location": "RACK-A-01-02",  
     "to\_location": "RACK-B-03-01",  
     "requested\_by":"user@example.com",  
     "requested\_at": "2025-10-28T10:30:00Z"  
   }  
     
   Response 409 (Duplicate):  
   {  
     "error": "DUPLICATE\_REQUEST",  
     "message": "Transfer already exists with this idempotency key",  
     "existing\_transfer\_id": "TRF-2025-001234"  
   }  
     
   Response 422 (Validation Error):  
   {  
     "error": "VALIDATION\_ERROR",  
     "message": "Destination location is at full capacity",  
     "details": {  
       "location": "RACK-B-03-01",  
       "current\_occupancy": 10,  
       "max\_capacity": 10  
     }  
   }  
     
   POST /transfers/{id}/accept  
   Authorization: Bearer {jwt\_token}  
     
   Request:  
   null  
     
   Response 200:  
   {  
     "transfer\_id": "TRF-2025-001234",  
     "status": "ACCEPTED",  
     "approved\_by": "user@example.com",  
     "approved\_at": "2025-10-28T10:35:00Z"  
   }  
     
     
     
     
     
     
   POST /transfers/{id}/complete  
   Authorization: Bearer {jwt\_token}  
     
   Request:  
   {  
     "completion\_time": "2025-10-28T10:55:00Z"  
   }  
     
   Response 200:  
   {  
     "transfer\_id": "TRF-2025-001234",  
     "status": "COMPLETED",  
     "completed\_by": "user@example.com",  
     "completed\_at": "2025-10-28T10:55:00Z"  
   }  
     
   GET /transfers/{id}  
   Authorization: Bearer {jwt\_token}  
     
   Response 200:  
   {  
     "transfer\_id": "TRF-2025-001234",  
     "status": "COMPLETED",  
     "pallet\_id": "PLT-12345",  
     "from\_location": "RACK-A-01-02",  
     "to\_location": "RACK-B-03-01",  
     "requested\_by": "user@example.com",  
     "requested\_at": "2025-10-28T10:30:00Z",  
     "approved\_by": "supervisor@example.com",  
     "approved\_at": "2025-10-28T10:35:00Z",  
     "completed\_by": "operator@example.com",  
     "completed\_at": "2025-10-28T10:55:00Z",  
     "timeline": \[  
       {  
         "status": "REQUESTED",  
         "timestamp": "2025-10-28T10:30:00Z",  
         "actor": "user@example.com"  
       },  
       {  
         "status": "ACCEPTED",  
         "timestamp": "2025-10-28T10:35:00Z",  
         "actor": "supervisor@example.com"  
       },  
       {  
         "status": "COMPLETED",  
         "timestamp": "2025-10-28T10:55:00Z",  
         "actor": "operator@example.com"  
       }  
     \]  
   }  
     
   Event Topics:  
     
   Transfer.created  
     
   {  
     "event\_id": "evt\_2025\_abc123",  
     "event\_type": "transfer.created",  
     "event\_version": "1.0",  
     "timestamp": "2025-10-28T10:30:00Z",  
     "correlation\_id ": "TRF-2025-001234",  
     "correlation\_type": "Transfer",  
     "payload": {  
       "transfer\_id": "TRF-2025-001234",  
       "pallet\_id": "PLT-12345",  
       "from\_location": "RACK-A-01-02",  
       "to\_location": "RACK-B-03-01",  
       "requested\_by": "user@example.com"  
     },  
     "metadata": {  
       "correlation\_id": "req\_xyz789",  
       "causation\_id": "cmd\_create\_transfer\_001",  
       "user\_id": "user@example.com",  
       "ip\_address": "10.0.1.5"  
     }  
   }  
     
     
   Transfer.accepted  
     
   {  
     "event\_id": "evt\_2025\_def456",  
     "event\_type": "transfer.accepted",  
     "event\_version": "1.0",  
     "timestamp": "2025-10-28T10:35:00Z",  
     "correlation\_id ": "TRF-2025-001234",  
     "correlation\_type": "Transfer",  
     "payload": {  
       "transfer\_id": "TRF-2025-001234",  
       "approved\_by": "supervisor@example.com",  
       "previous\_status": "REQUESTED",  
       "new\_status": "ACCEPTED"  
     },  
     "metadata": {  
       "correlation\_id": "req\_xyz789",  
       "causation\_id": "cmd\_accept\_transfer\_001"  
     }  
   }  
     
     
   Transfer.completed  
     
   {  
     "event\_id": "evt\_2025\_ghi789",  
     "event\_type": "transfer.completed",  
     "event\_version": "1.0",  
     "timestamp": "2025-10-28T10:55:00Z",  
     "correlation\_id ": "TRF-2025-001234",  
     "correlation\_type": "Transfer",  
     "payload": {  
       "transfer\_id": "TRF-2025-001234",  
       "pallet\_id": "PLT-12345",  
       "from\_location": "RACK-A-01-02",  
       "to\_location": "RACK-B-03-01",  
       "completed\_by": "operator@example.com",  
       "duration\_minutes": 25  
     },  
     "metadata": {  
       "correlation\_id": "req\_xyz789",  
       "causation\_id": "cmd\_complete\_transfer\_001"  
     }  
   }  
     
     
   Transfer.rejected  
     
   {  
     "event\_id": "evt\_2025\_jkl012",  
     "event\_type": "transfer.rejected",  
     "event\_version": "1.0",  
     "timestamp": "2025-10-28T10:40:00Z",  
     "correlation\_id ": "TRF-2025-001235",  
     "correlation\_type": "Transfer",  
     "payload": {  
       "transfer\_id": "TRF-2025-001235",  
       "rejected\_by": "supervisor@example.com",  
       "reason": "Location capacity exceeded",  
       "previous\_status": "REQUESTED"  
     }  
   }  
     
     
     
     
     
     
     
     
     
     
 


3. Data Model

| Nama Kolom | Keterangan |
| :---- | :---- |
| id | ID unik transfer (Primary Key) |
| pallet\_id | ID palet yang dipindahkan |
| from\_location | Lokasi asal |
| to\_location | Lokasi tujuan |
| status | Status transfer (REQUESTED, COMPLETED, dll.) |
| requested\_by | Pengguna yang meminta transfer |
| approved\_by | Pengguna yang menyetujui transfer |
| requested\_at | Timestamp kapan transfer diminta |
| approved\_at | Timestamp kapan transfer disetujui |
| completed\_at | Timestamp kapan transfer selesai |

| Nama Kolom | Keterangan |
| :---- | :---- |
| idempotency\_key | Key unik dari client (Primary Key) |
| transfer\_id | ID transfer yang dibuat (Foreign Key) |
| request\_status | Status pemrosesan (PROCESSING, COMPLETED) |
| response\_body | Respon JSON yang di-cache untuk dikirim ulang |
| expires\_at | Waktu expire key |

4\. Workflow & Reliability 

Adopsi Outbox Pattern untuk Publikasi Event

Mekanisme: Perubahan data dan penulisan event ke tabel outbox dilakukan dalam satu transaksi database yang sama. Lalu kafka (message broker) akan membaca penambahan data dalam tabel outbox untuk melakukan publish event sesuai data pada tabel outbox dengan mekanisme retry jika gagal. Outbox Pattern memastikan bahwa jika transaksi data berhasil di-commit, event pasti akan dipublikasikan. 

5\. Observability & Ops

| Komponen | Tools | Tujuan |
| :---- | :---- | :---- |
| **Logging** | Zerolog (JSON) | Audit & troubleshooting (wajib menyertakan correlation\_id) |
| **Tracing** | OpenTelemetry  | Trace end-to-end (DB \-\> Publisher \-\> Broker) |
| **Metrics** | Prometheus \+ Grafana | Memantau antrian (lag), error rate, dan durasi proses |
| **Health Checks** | /healthz, /readyz | Liveness & Readiness (Readiness wajib cek koneksi DB & Broker) |

6\. Security & Compliance

Penerapan keamanan akan mencakup tiga bagian utama: Autentikasi/Otorisasi, Keamanan Aplikasi, dan Perlindungan Infrastruktur.

| Komponen | Deskripsi | Prinsip |
| :---- | :---- | :---- |
| **Autentikasi** | Semua endpoint yang diamankan akan mewajibkan **JSON Web Token (JWT)** yang valid. | Verifikasi identitas pengguna. |
| **Otorisasi (RBAC)** | JWT akan berisi claim roles (misal: operator, supervisor). Akses ke endpoint diatur menggunakan **Role-Based Access Control (RBAC)**. | Menerapkan prinsip least privilege (hak akses minimum). |
| **Contoh RBAC** | operator dapat POST /transfers, tetapi hanya supervisor yang dapat PUT /transfers/{id}/approve. | Pemisahan tanggung jawab akses. |

Keamanan Aplikasi

| Mekanisme | Implementasi | Tujuan |
| :---- | :---- | :---- |
| **Validasi Input** | Validasi skema pada semua payload request (body, param, query). | Mencegah injection dan data yang tidak valid. |
| **Manajemen Secret Key** | Kredensial tidak boleh hardcoded dalam kode. | Mengurangi risiko kebocoran kredensial. |
| **Penyimpanan Secret** | Untuk staging/production, secret dikelola melalui Secret Manager. Untuk lokal, .env digunakan. | Sentralisasi dan pengamanan kredensial. |

Perlindungan Infrastruktur (API Gateway)

| Mekanisme | Implementasi | Tujuan |
| :---- | :---- | :---- |
| **Rate Limiting** | Menerapkan rate limit di level API Gateway (berdasarkan IP atau token). | Melindungi sistem dari serangan brute-force atau Denial of Service (DoS). |

7\. CI/CD & Testing

Pipeline CI/CD:

Lint & Static Analysis: Menjalankan linter untuk memeriksa kualitas kode dan kesesuaian syntax secara otomatis.

Unit Tests: Menjalankan unit test untuk validasi pekerjaan. Build akan gagal jika coverage atau pass rate tidak memenuhi batas yang ditetapkan.  
Build Application: Compile kode yang menghasilkan aplikasi yang siap digunakan.  
Containerize: membungkus aplikasi dalam container image.  
Push to Registry: Mengunggah container image yang baru ke registry.  
Deploy to Staging: Melakukan update image yang running pada Staging menggunakan image yang telah dibuild.  


[image1]: <data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAeIAAAGRCAYAAAC5X7DMAABVdklEQVR4Xu2dB7jT5NuHPxyoKLgXf7cie4OA7L33lL33XrJkLxUERBFlDxUBZS/Ze++995LNgTMYPl+f55zENjkj57Rpkvb3u677SvMmp02e9Lx337RN/48QBEEQBLEs/6dtQBAEQRDEf4GIEQRBEMTCQMSIpdm5Yx99+mleAAAIGrSBiBFLwyK+fv02RUQ8BACAgCdbtlLabhAiRqwNRAysZMWKlbo2AMyERXz79m1BCUSMWBqIGMREkyZNacSIUTR69I+6Zczzz7+ga4svefLk8Zi/ceMWpU+fQbceM3HiJF0bAPEFIkZsF4gYxMTMmbPp7t176nzZsmVlGhJyX9qTJHme/vnnurS1atVa2ho0aEhLliyjGjW+oAsXLtHw4d/RgQOHKGXKlLLekSPH6NatO/T++x/IvFbExYoVFxmfPHlK5l999VW6efM2hYdH0A8//Kg+3rPPPkv37oXKcp5PkiQJXbp0xfVcvkFnz56n8+cv6PYHAAYiRmwXiBjEhFbE4eEP6P/+7//UefcR8TPPPCNyTJs2rYhYaWcR87R69RoyLViwkOvvnhdx8rxWxHz/yZP/j95+O7nMN2rUWF3mPiJ+8823ZNqnTx+ZFi9eXF3G950oUSLZXvf7BoCBiBHbBSIGMcEiPnHiJJ07Fzm6zJ49O4WGhtOdOyEynzhxYtfo85zcrlq1mkw3bNgUq4hfeeUVOnr0uIib5z/88EN1XZb+X3/NldvJkiWT6VtvveXqMO+KVPm+N23aIu3899zG8ud5RcQ84ub1v/yyG4WFRaj3DYACRIzYLhAx8AUsxePHT+ratfB68R2p8ilnbRtz7NhxXRtz48bNeD8GCB4gYsR2gYgBAMEERIzYLhAxACCYgIgR2wUiBgAEExAxYrt4K2LtpeOAMfr0ifwQk6/RPg7wHm2NfYH2MUD86NX9a11NjQIRI7aLL0SMxC9rVm8yVcSI78L11NbYF+A4JTz//vsvRIwEViBi/4dF3KPHULk4BV+UQltTb8Dx8G24nnyc+CIm2lp7A45TwsMi7tppgBwX/jqdtrZxAREjtgtE7P9AxM4JRGy/QMRIwAUi9n8gYucEIrZfIGIk4AIR+z8QsXMCEdsvEDEScIGI/R+I2DmBiO0XiBgJuEDE/g9E7JxAxPYLRIwEXMwWcYVyDWSaKkXkeg8fPnRfHGfSpymkbfIqx46eoi6d+lPaVPm1i+KVLBmLaZsMxyoRP378mDZu2C63M2coKtMZv89zXyXO1K3dRtvkVUZ89wt92WUgpf40n3ZRgsMd9ZnT57XNCYpVIs6Wubj8z/DUzAwZ9L22yXBqVG1OnTr0o3SpC2oXmRqIGAm4mC1i7kxYAHP+WkJhYeE0asR4ac+Uvogsu3fvPh0/dopWrFhPpUvUpkePHkm7sh6LmOcnjv9d5qtVaeqSSKQEd+/a79qGCJo0YYbML1q4Qtb9Y0akXHJmL00Z0nqKXBFoeHg4nXZ11j/+MIny5q5AeXKVl/apk2fJffB2MHzfFV0vJsaP+1Xaq1RqQgf2H5Hbyn1xZ8TzR4+elHkWrfLCI7pYJWJO0cLV6dat2zR54h8yXzBfFTk+LMK0qQrI7V/GTqOR342jwQNH0alTZ2VfVq7YIOuziHn+0sUrMl8gbyUqXKCq3B7+7U+Rj1Gouky5k+d1z569IPebJmV+yu9a3z3po47P3r2HZNqr59cy3bJ5p/zK06ZNOyiN60UTd77379+PPL5RLx6yZykpz6MtW3bJ84iTO2c5yvlZGfpz9iKZ523jx+UsW7pG/v7EiTMy36lD31iPE8cqEXOU2nB4O1s27y63ixWuIfObNm6X6Z07d6lxg07UuGEn9fn+y8/TZdnvv82V+b+XRe77mTPnZdqoQUfi/510qQuoz2OuG6dU8Voy7d/3O7U+aVLmo0L5q8htJdmylJDpMdf/L4efW/w84mP9s+s5NO6XyP8ZDs/z7RJFa8p8dtffKi8GDx44SnVcz6sd2/fSJNfzktdbMP9vWRZdIGIk4GK2iIu6Oo2dO/fJP8/sWQspY7rCHsvbt+0tAgsNDZX5fHkqyrRt614yVUbELAzubHmkw/fFYuZt585knKvT4fB98zIOL1Nu8zpKlM6Nf2h+n6vzHzlinMwvmL9cprVrtpYpdygs4gnjf4v8w6j07T1Mpu4j4rlzlspU6fDjGo1ZKWKuEb9wuHs3hC66ZOo+EuV6cU3GuF6cKLVTOsvMUftbs0ZLmfbsNoS2ugQYFhYm6/IvHimjq9y5ysnUvUb167STKf/UoXtYIly3rVt3y3zXzgNkyiN3Xsb3yy/gbly/qda3SsXGMnU/q6E8XxYuiDyOyosxfqGlJGf2SNEosmrWpKu6LKbYQcR8xoAza+YCmeb9vIJMu3aObN+wfivViXreXrnyj+v/+ab8v3Aqlm8o07/+XCxTJYULRr54ch8RK/+byt92i3rc3bsOyJQFyy9glfDzh6XJZzX4WCkvhvhY/zg68jnEx5v/hoWvPKfuuWqp3J4w7jfav/+wep/KMY4tEDEScDFbxEePnKAyperI7exZS1Jq1yvr+/dD1X9uRcSKLHl06h5PEd+j8+cvyT/iBDcRjx0zxeNv8uauSDt27FX/2d2TLXPkq/jQ0DA6d+6iKmKlA69Xu626Lot46pRZcptHi5y+ffQiXrxopUyVTuTChcvqsuhipYgb1Osgx4HTu9c3NNjVEZ84flpq5S5iJTzidI9yappFvGXLTnlBoxNxzkgRK/lpzFSqWyv2U9qKHFnEfH+KiBnuyFnE2tPXyjHh5HMd859+nKzOKyLmTJ40kx48eEB5Po8866E8VpuWPdV1YoodRMzScY8i4h6uY8CJTsRFClZT1+csWbxKpu2iXrDEJuICeSvLlJ8fnF0796vrRJd+fYYT/wY0/18rYRFzFBEr4WMYEnIvRhEradqoi7ZJDUSMBFzMFjGHT1Fx+FX53r0H5Xbnjv1dHcg2EcHly1c93jtu06oXDRowUm73cgmLM3TwDzKdOWO+2kFwmjf9UsTG4dOtLHbln3zYNz9R65Y9dEIuW6oujYnqtFnEXw/9kX4eGzmq5o6/ScPOtGf3gaj3VLdJ++lT52QkyZ3NgweR29qt6yCZbt+2h1q1iDxtyLl5879/8OhipYh5+0+fOiu3+dSz0il2aNeHrl69Rj1d27VyxXqPv+GRI59a5PApTw6f3eDwaOiH7yfJ7YiIB1LvgVHHjuvK96vUv/uXg2TePfyCiiXC8uAMHTya7t4Jkbcr+FjwNnX/crAs4/vp2L4vDft2rMz36B4pIg6/IOjZPfK5wuHROqdzx37q849lzMdW2Z5pU2er68cUK0Xcq0fkaXoOP6+VOvBx48yeGXkMjrleyHIN/162lvp89a20cT1ateghx4fDL7A4/AKU74try/93HOUsDz8vBw/8Xv1fcx9F8wsk7bHr1/c7qlWjlbwQ4PALniaNOssZoZXLI59DfDaD/19Gj5ogj8vzHH5MZf/4xbWSH76f6PE/HF0gYiTg4g8R2znKiNifsVLETooyIrYyVoo4PlFGxMEQiBgJuAS7iK0IROycOEXEwRSIGAm4QMT+D0TsnEDE9gtEjARcIGL/ByJ2TiBi+wUiRgIuELH/AxE7JxCx/QIRIwEXiNj/gYidE4jYfoGIkYALROz/QMTOCURsv0DESMDFFyIG8cdMEQPfYpaIQcKBiJGAirciZsLDH8g/hd34v//7P12b3fC1iBnunLSPYzeccGzc8bWIFbSPYxeccnwgYiQgAhFbC0TsDCBiewIRIwERX4jYrnBnom0D9gDHxt4E8vGBiBHbBSIGVoBjY28C+fhAxIjtAhEDK8CxsTeBfHwgYsR2gYiBFeDY2JtAPj4QMWK7QMTACnBs7E0gHx+IGLFdIGJgBTg29iaQjw9EjNguEDGwAhwbexPIxwciRmwXiBhYAY6NvQnk4wMRI7YLi1h7+bhAgTsTbRuwBzg29ibQjw9EjNgyyhMzkODORNsG7AGOjb0JluOjBCJGbBHtEzQQCJbOxIng2NibYDk+SiBiBDEp3Jkg9gyOjb0TbMcnuPYWQfyYYOtMnBQcG3sn2I5PcO0tgvgxwdaZOCk4NvZOsB2f4NpbBPFjgq0zcVJwbOydYDs+wbW3COLHBFtn4qTg2Ng7wXZ8gmtvEcSPCbbOxEnBsbF3gu34BNfeIogfE2ydiZOCY2PvBNvxCa69RRA/Jtg6EycFx8beCbbjE1x7iyB+TLB1Jk4Kjo29E2zHJ7j2FkH8mGDrTJwUHBt7J9iOT3DtLYL4McHWmTgpODb2TrAdn+DaWwTxY4KtM3FScGzsnWA7PsG1twjixwRbZ+Kk4NjYO8F2fIJrbxHEjwm2zsRJwbGxd4Lt+ATX3iKIHxNsnYmTgmNj7wTb8QmuvUUQPybYOhMnBcfG3gm24xNce4sgfkywdSZOSWhoKD399NPaZsRGCbb/neDaWwTxY4KtM3FKSpUqRQsXLtQ2IzZKsP3vBNfeIogfkzJlStq3b5+2GbE4wdbJOzHBdox0e/vpp3kBAD6CO5RPPvlc1w6s4cMPs9Mrr7yjawf2gv9vtG3+xp/RiThbtlIUEfEQAOAjuFN58823aP/+A7plwH9cvXpNjoW2HdgPq48TRAxAAHLs2AnKlCmTdDA5c+ak69dv6NYB5jFixEip/a1bd3TLgP2wg4hv374t+CMQMQAGKFSoUNTI9k3dsoEDB3nMb9263WN++PDv5G+TJk0q86+++iolTpxY2l599TXd/SWUnDlzyfSFF16Q6b17obR27Xp13n1Zo0aN5fFfeeUV3f0EGk888QQ99dRTunZgXyBiiBgAD1hoM2fOktvLl6+k8PAH8vUXFiqPsBQRh4TcF9GNGzfe4++1nUqiRIkoefLkcrtOnbr0wQcf0JNPPinrpUqVSmQ/aNBg+uijj2Rd5W8++uhjeu+99yk0NJxef/11eumll2Vb3O+XpwsXLqJr125Qr15fyXzv3n1p2rRf6ebN27RhwyZp++STTzy2KdC4fz9M6vn888/rlgH7o/2f8TcQMQA2w13EzMqVq9Xb9evXV0U8YcJEEaN2RBwWFkH58uWndOnSy/zLL7+sLuN2niojtsKFi8ht7ogaN25CVapUlfa5c+fJ9NNPP6XOnbvQ0aPH6dChI/TXX3PV+ypZspRImm9369Zd7czq1asvLxp4fvHiJdJ2+/Zd1/96NipSpIjHtgYCVapUkX3VHgfgHCBiiBgAD1huPXv2VOe3b9+hjkSbNm2minjKlKmy7tq163T3wfTvP0Cm7iLm9415qoi4WbPmMuWO6M8/59AzzzwjtzNkyEgjR46Sx+3du4/IXXv/x4+fcAl7vtxOkiSJnP7m2yziM2fO0ooVK2nRosUef1O6dBnd/TgFroP7/OXLV6WObdq01a0LnAVEDBEDoKNTp8705JNPuf4/sosM+fQxn07m2/fvh4r0+DZ3IMrpX4W3304ugqhdu7bM37x5S+1oeNTGt+/duy/ziogXL14q7SdOnJLTzIqQGd4WZZ6XKY/DLwKU+23VqjUNHjxEbrOIlXWWLFkq0xdffFG2qV+//h7b6iTcO+u33npL5vmT0dr1gPOAiCFiAGzFjRu3aOrU6XTy5Gl6//33pa1q1aqqmPfvP6j7G3fu3AnRtTkdZd+ZZ599VrccOBuIGCIGwFEUK1ZcldKMGX/olnM7v8+tbXcq589f8BDx3bv3dOsAZwMRQ8QAOBI+Nd2yZSvpxJ57Lgn9+utv0q4IS7u+U3GXcKDtG4jE6mMKEQMAvIbfK61Vq1aMwjpz5mJAcPLkWTpy5KSu/dy5y7qaAOcAEUPEAAQMWhHzB8y43d+X8PNnBvQfSStWRP/JdeAMIGKIGICAgTu0GjVqyAUu3NsDXcTz5y+jf/65rn6vGjgLiBgiBiDggYiBnYGIIWIAAh6IGNgZiBgiBiDggYiBnYGIIWIAAh6IGNgZiBgiBiDggYiBnYGIIWIAAp64RDxx/AyV+GTShPit37hBJ20Tde7YT9sUr0DEzgcihogBCHjiEnHd2m21TRR6P1SmN27c9Gh/+PChejtNyvz/LXDlzu27HvP8IxVK7t4N0YmY2yZP/MOj7fp1z8fTzmsDETsfiBgiBiDgMSJi/s3iO3fu0rGjJ6l3r2+kfeCAUTJt3DBSoKlSRN5PxnSFZaqI+N9//6UJ436X23z1q0MHj9GYHyfLPCf1p/lkmj1LSbWNU7tma5fYH9Ga1ZtkXrn/XJ+VkWnhgtVkOuO3uZF/EE0gYucDEUPEAAQ8RkSshEXMvwDFKRIlwmlTZss0JhE/ePCAalRrLsLesH6biDgsLFyWcfLkKi9T7YiY7y9n9jJUIG9lmc+SsZhMs2UuIdNFC1fIdOSIcZF/EE0gYucDEUPEAAQ8CRXx7Vt3XHLtTDlc/QRHK+IunfpT1UpN5Hb6NAWpWZOutG3rbp2I69VpR/VdlC1VT23j09JnTp+X292+HCxTvt8G9dpTt64DZZ7vv3yZ+rJuTIGInQ9EDBEDEPDEJWK7RBkRK1FGxLEFInY+EDFEDEDA4xQRJyQQsfOBiCFiAAIeiBjYGYgYIgYg4IGIgZ2BiCFiAAIeiBjYGYgYIgYg4IGIgZ2BiCFiAAIeiBjYGYgYIgYg4OGOpmWL7gFJieK1IGKHAxFDxAAEPCdPnhP27DnoF55++lldm5mcOXMeInYwEDFEDEDQwLLyB9yxatv8AUTsTCBiiBgA4GOs7liBs7D6+QIRAwACDqs7VuAsrH6+QMQAgIDD6o4VOAurny8QMQAg4LC6YwXOwurnC0QMAAg4rO5YgbOw+vkCEQMAAg6rO1bgLKx+vkDEAICAw+qOFTgLq58vEDEAIOCwumMFzsLq5wtEDAAIOKzuWIGzsPr5AhEDAAIOqztW4Cysfr5AxACAgMPqjhU4C6ufLxAxACDgsLpjBc7C6ucLRAwACDis7liBs7D6+QIRAwACgitX/qEzZ84J3LEqt7XrAaAFIoaIAQA+gjtULdp1ANBi9fMEIgYABAxhYREeEg4Pf6BbBwAtEDFEDADwIYqEx479WbcMgOiAiCFiAIAP4feKn3jiCV07ADEBEUPEAAAfc+3aDV0bADEBEUPEAAQF27btC0ju3r2v21fgLCBiiBiAoCBdukLUrlXPgKJZo850/fot3b4CZwERQ8QABAUs4kDL38vW0MWLV+jOnRDd/gLnABFDxAAEBYEq4lOnztI//1zX7S9wDhAxRAxAUAARA7sCEUPEAAQFEDGwKxAxRAxAUAARA7sCEUPEAAQFEDGwKxAxRAxAUGCWiG/evKVt8lsg4sAAIoaIAQgKjIg4Tcr8NHzYz3K7cYNOMi1WpIZMb968Tf/++6+6LidVirwyrVyhsdrmvs63X4/xaNf+vTZxLdcGIg4MIGKIGICgwIiIv+wykDKmKyy3FRFPnDBDptGJeOPG7R7z34+cQPPmLqX9+w7Trp37qFP7vnTo0DG65hLltCmzaeYfC2S9HNlLyzR9moIUFhpGV69ep359v6Pr127Q2DFTafOmHa5tfiDrKNPoAhEHBhAxRAxAUBCXiBcuWE7Zs5R0ybEQPXr0WEQ8YvjPtGPHXlkenYg3b95JYWHhrnU7yrIsGYvRd64R9Zy/lshyZUT85+xF1Lljf4HT3yXdRQtW0IkTp6lrpwHSltMlZ368+nXayXypErXpt1/nyO2YAhEHBhAxRAxAUBCXiFminIcPH9GC+cvVEbGSlSvW05Ytuzza0qYqIFOWKKdRw04i22+G/ijzGdIWpoMHj9KFC5dlpPvo0SNpv3zpKlWpGHk6W7mPfLkr0tkzF6hAvsoy37vXt64XBiXkdkyBiAMDiBgiBiAoiEvECY0iV452xOyeuN4jjm75z2OnecxrAxEHBhAxRAxAUGCWiM1IeHgETZoY+d50bIGIAwOIGCIGIChwkoiNBiIODCBiiBiAoAAiBnYFIoaIAQgKIGJgVyBiiBiAoAAiBnYFIoaIAQgKAlXEhQsXpf37D+r2FzgHiBgiBiAoYBEfPnQ8oPhjxjyaNesv6ciZTJkyU2houG7fgb2BiCFiAIKCurXaU63qrSlvznL0XvKM9NG7WahGlZamwPevbTML91PT589fVKWcJ09eXQ2APYGIIWIAAp6LFy9TokSJ6IknnqDLl6+KuMyEO1Ztm9lo95np33+gKuapU6dRePgD3TrAeiBiiBiAgOXkydPSyb3xxhsUEnJft9wsrO5YtbCAGzVqLNuVLFkyWrJkmW4dYB1WP18gYgCAz5k0abJ0bkmTJrVkFGh1xxob167doKpVq6r12bp1u24d4F+sfr5AxAAAnzFlylTp1PLmzWeJgBWs7liNcvv2XXrzzbdke1955RXasWOnbh1gPlY/XyBiAIBXHDp0RDqyxIkTy08VapdbgdUda0Lh99Kfe+452f5ixYrRjRu3dOsA32P18wUiBgAkiBUrVkkHliZNGgoLi9AttxKrO1ZfMHfuPBkl87507NhJtxz4DqufLxAxACBetGvXXhWwXb8za3XH6mt++WWc7BPz9dff6JYD77D6+QIRAwAMUatWLemwOnToaOn7v0awumM1k169esv+8dfBOnXqrFsO4o/VzxeIGAAQI/fuhUonlSRJEt0yO2N1x+pP+Kthymj5+vWbuuUgbqx+vkDEAIBoOXjwkOUdVEJx6nZ7A5+lYCl/8MEHumUgdqx+vkDEAIBosbpz8gYnb7u38IVD+BPs2nYQM1Y/XyBiAICOZ555ho4ePa5rdwpWd6xWkzx5cvlambYdRI/VzxeIGACgw+qOyVucvv2+ADUwjtW1gogBADqs7pi8xenb7wtQA+NYXSuIGACgw+qOyVucvv2+ADUwjtW1gogBADqs7pi8xenb7wtQA+NYXSuIGACgw+qOyVucvv2+ADUwjtW1gogBADqs7pi8xenb7wtQA+NYXSuIGACgw+qOyVucvv2+ADUwjtW1gogBADqs7pi8xenb7wtQA+NYXSuIGACgw+qOyVucvv2+ADUwjtW1gogB8DEH9h+ltGkLUebMxR0Ld0zaNifh9O33BaiBccysFUtW20dogYgB8DEs4lateuranYTVIwRvcfr2+wLUwDhm1oolGxYWIWiXua8DEQPgQyBi60no9teoUYNGjRqlazfCzZu3qWLFSjLVLouNhG5rXJh1v4GImbViyf7zz3VBu8x9HYgYAB8CEVtPQrb/448/lp8SHDhwkNp24cJFj3WuXv1Hprdu3dH9fcaMGWX65ptvyZTv686dEI91+PedtX/nzsWLl6K9zWi3JS4SUoNgxcxaQcQAWABEbD0J2f6nn37aY175KcGkSZNSaGg4vfTSSzKfP38BmY4Z85PI1n39Xbv2yG0W7o4dO2U5S5vlPnXqdFn25JNPyvSll16W6auvvurRzqcwX3zxRY/HGjx4iMe2GSEhNQhWzKwVRAyABThVxFeu/CMdkhbtek4gIdutFXG5cuVlmihRIhHxoEGDZT5Zshfp888/F+7cuau7n2effdY1er2krsO33UfZgwcPFdlmz55d5hURv/nmm+o6LGXl73m+Y8dO8oJgz559useLiYTUIFgxs1YQMQAW4FQRMywMp0uYSci2z579l0u+5Shnzlwyz6eaa9WqRYsWLfYQ8YYNm6hkyVJUqVJlj1PNvH6rVq2pZctWMhJOliwZ1a5dR17guIuY+fzz3OptRcQs5sqVq9CpU6epTZu2VK1adSpcuAjdvXtPlhUqVJjmzJmn2+6YSEgNghUzawURA2ABThYxo0i4Vq3aumVOwcyO1SmgBsYxs1YQMQAW4HQR161bz9SOyR84fft9AWpgHDNrBREDYAFOFzHDp2K1bU7CzI7VKaAGxjGzVhAxABYQCCJ2OmZ2rE4BNTCOmbWCiAGwAG9FzP+UIC/duqX/RLJRzOxYnQJqYBwza8XPZYgYAD/jCxEHe/LmrUg3b97x+J5ufDCzY3UKqIFxzKwVRAyABUDE3odFfPbshVg7r9gws2N1CqiBccysFUQMgAVAxN4HIvYe1MA4ZtYKIgbAAiBi7wMRew9qYBwzawURA2ABELH3gYi9BzUwjpm1gogBsACI2PtAxN6DGhjHzFpBxABYgFNEfPv2XXr8+LG22Wc5c+a8a38eaJsNBSL2HtTAOGbWCiIGwALMFnGeXOUp9af5ZHr3Toh2saGwII8dOyXTuFLri1Y0bepsypqpmHZRrAkLC0+w6CFi70ENjGNmrSBiACzAbBFz8uepqN7u0qk/pUqRl0JDw2SaPk1Bae/Yvg99Ub2FOl8gbyVZfuPGLUqXuqDAyZiuiLQ/fPiQHjx4QD26DaE6NVur958pQ1GZKtLOkrGYuv7Dh49o2LdjqWqlplS5YmNZfujgMbp167a8WOAcPnxc1ufH+/fff+V29iwlIu88hkDE3oMaGMfMWkHEAFiAv0XcuWM/mT5+/C916tCPChesJvMd2vWRae5c5WTKI+h6ddqJDMPDI2TEymGRjv1pKpUsXktE/OjRI2l3z7ZtuylNyvxye9DAUbJ+9iwlRcQPHjyUdh79zp65kDJHiZs7Hg6LV8m0KbPkb/nFQ2yjZYjYe1AD45hZK4gYAAuwSsS//zZHpg3qdZCpu4hZvkqWLlntIeItm3fKlAUcnYh55Mv5fuQEmS6cv1ymvJ67iDnZMpegn3+aJrcVEWfPWlJdvnz5OvW2+zZpAxF7D2pgHDNrBREDYAH+EPGa1ZvU23v3HJQpi23mH/NleuTICdqzO7J91aqNMl3hkuCsmQvk9qNHj1Xh7tt3mH74fiJdu3ZDRqlaQW5Yv40G9BtBBw8elXk+1fzD6Enyg/c8Cncf2R47dlKdDw+PFD3f32+//kVbt+ySeR41L5j3t/o30QUi9h7UwDhm1goiBsAC/CHiQA9E7D2ogXHMrBVEDIAFQMTeByL2HtTAOGbWCiIGwAIgYu8DEXsPamAcM2sFEQNgARCx94GIvQc1MI6ZtYKIAbAAiNj7QMTegxoYx8xaQcQAWABE7H0gYu9BDYxjZq0gYgAsACL2PhCx96AGxjGzVhAxABbgCxGDvBCxl6AGxjGzVvxchogB8DPeilhB+ef1FYkTJ6YBAwbq2r2BO7DTp8/q2n2Jti5GMLNjdQqogXHMrBVEDIAF+ErE/DOFvoI7mtKlS+vafQHf982b3Inol/kCbV2MYGbH6hRQA+OYWSuIGAAL8JWIfcUnn6SgjBkz6tp9BV/q0syOLCHYbXusADUwjpm1gogBsAA7iXjLlm30zjvv6Np9zcGDh03tzOKLnbbFKlAD45hZK4gYAAuwi4h79frK1A5GS1hYhF8fLzbssh1WghoYx8xaQcQAWIAdRLxy5SpKlCiRrt1suLMxs1Mzih22wWpQA+OYWSuIGAALsFrEFy5cskTCCvXq1aO33npL1+5PzOxYnQJqYBwzawURA2ABVovYzE7FKF9+2Y1eeuklXbu/sEMNrAY1MI6ZtYKIAbAAK0WcOnVqCg0N17VbAXduJ0+e1rX7AzM7VqeAGhjHzFpBxABYgFUixteI/sOqx7UTqIFxzKwVRAyABVgl4nfeeZdOnTqja7eSF1+05vS0mR2rU0ANjGNmrSBiACzAChHfvx9GTzzxhK7dau7evUf16zfQtZuNmR2rU0ANjGNmrSBiACzAChHv3bufatasqWu3A2Z2cjFhxWPaDdTAOGbWCiIGwAKsEHGGDBno/PmLunY7YGYnFxNWPKbdQA2MY2atIGIALMAKEZvZkXiLFdtmxWPaDdTAOGbWCiIGwAIgYk9efPFFVwdzR9duJnauh79ADYxjZq0gYgAsACL25L333pevVmnbzcTO9fAXqIFxzKwVRAyABUDEnkDE1oAaGMfMWkHEAFgAROyJFdtmxWPaDdTAOGbWCiIGwAIgYk+s2DYrHtNuoAbGMbNWEDEAFuBvESdNmox69Oipa7cDfKWvjBkz6trNxsyO1SmgBsYxs1YBIeLw8AeykQDYhQrlGuqep+74S8Q3b96SnxvMli27bpkd6Nmzp6kdXGxY9bh2AjUwjpm14j4jIERcvnzsHR8A/qS8S8T8vGS0yxhfi/jEiVOu/4EK0lkwTz75JL377ru0bNnfunWt4vr1m9SrV291G1977TXdOv7EzI7VKaAGxjGzVhBxAHL16jXq2LGTrh34j7Kl68k/1e3bd3XLGG9EvH37TqpYsZIqNCZfvnw0Y8YfunWt5tdff6OkSZPKNvJvD/fq9ZVuHasws2N1CqiBccysFUTsUCZOnETvvPMOnTx5Srfsqaee0rXFxoQJE3RtcfHmm2/p2sB/+ErEGzduoho1vvCQbo4cOWjJkmW6de3AvHkLKFOmTOq2Nm/egs6cOatbzw6Y2bE6BdTAOGbWCiJ2MMoHXF577XXKkiWL+nNy/ITJnDmzfC+zTp26NHnyVEqbNi0tWLCQkiRJIvV67rnnaMiQobRz526qUqWK3D58+Cg1bdpU7ot/Eefpp5+W++O/4Sn/cs9vv/1OISH3pY3/5t69UEqe/H8e63Hn26RJU/kQTufOXShx4sS6bQ90EiLiXbt2U/bs2eXYKCLjY7F58xYKDQ3X3YcduHLlKqVLl07d3sKFi9Dx4yd169kRMztWp4AaGMfMWkHEDsZdxDxt06atTBXxsYiVA5siRQp6/fXXKVGiRDKfLVs2EevNm7c9RsQsYuW2u4gvX75Ku3fvVZe5j4i1Ij548LBMu3b9Ui5dyCjrBgsxiZhf4OzatUfew1Xk9cwzz1DduvXkRY32fuwEv8fbsGEjdbtfeeUV2r//oG49p2Bmx+oUUAPjmFkriNihnD59hlKnTi0duxERf/LJJ3Tt2g0R8Y0bt2TUwh/wGTBgIG3YsIlWr15Ld+6EeIiYn3inT58VwfKIrHLlyqpYSpUqLcINC4uQEdzOnbt0Ip47d56MuP19xSQ7wCLm2s2aNZsyZMioyitZsmRUokRJWr9ui25EbDf42s8jR45Ut/2DDz6g8ePj/zaGXTGzY3UKqIFxzKwVRBwksDD5h+GVeR598Slm7XrucF21o7SLFy/p1uP7junTwfyY7o8bqPALopEjR8lZCkVc/IKoWbPm8uEq7frRnZq2A5MnT6EPP/xQtp9ftA0cOFD2TbteIGBmx+oUUAPjmFkriBiABNC7dx8ZISrSZfr06UvHjp2Q5TGdmlawi4j5TEaaNGnUfeCzKufOXdCtF4iY2bE6BdTAOGbWCiIGIBr4OcUS7dCho4dsn332WfruuxG69bXYUcS8Ldmzf6buC498tesEE2Z2rE4BNTCOmbWCiAFwsW/ffmrf3lO6PFIcOfJ73bpGsIOI+QN2PHJX9idduvS0du163XrBipkdq1NADYxjZq0gYmAr7t69T2vXbKHRoydTly6D6IsarShPngryJIyLNGnyU/GiNalRo840ZMiP9Ouvc2j/viO6x+DTx/XrN5BPKyuSyp07N/388zjdugnFChHz/8G33w6TUTvvU/LkyWnChIm69UAkZnasTgE1MI6ZtYKIgSXwMRvQdyTlz1fZU6apC1CH9n1p2bK1tGf3ATp75jzduXNX+5SINo8ePZJPhh8/doo2b9pBU6bMopoukbvff4oUeei99zK5RD1cPiWu3S5f4S8RL1y4iFKmTKW+oBg9+ge6deu2bj2gx8yO1SmgBsYxs1YQMfALp46c9hDiyZNntYfZ76lTq626PZ079NdtszeYIeLIC6k8r0q3atVqunWAcczsWJ0CamAcM2sFEUfhLolgI3OmYrp6+IqbN+/IYxQr+gU9fPhIe2htkxHf/SLbmSZNQd0+JARfiJi/h1yvXj1VvFmzZpXriGvXAwnDzI7VKaAGxjGzVtz3QMQRkTsZrDFLxPv2HnFcXWfPWijbrN2X+JIQEfP3dd0/XMWXu1y61J7XlA4EzOxYnQJqYBwzawURR+E0YfgymVwi5icAX+5SWxdvcGpNt2zeSUeOeHe9ZCMizpYtH73xxpvyD86XE+UfTAgLs+c1pQMRMztWp4AaGMfMWkHEUThVGr6ImSKuVLGx9uFsH97u/fuPxPpPERfRiZgvlOH+gw7Fi5cPiquO2RUzO1angBoYx8xaQcRRQMTmiLhHt6EyvXrlmvZhbRV+//qLai1kW1et3KCKOKZLd8YFi3jbtu308cefyD8w/8hD0aL/vQUQ3alp4F/M7FidAmpgHDNrBRFHARF7J+Ljx0/Q0KFf0/vvv6+O+NxrWqpkbZkvWbwmrV272e3RrcuDB/y7zjNku5h5c5ZK+/79h6MV8bBh3+n2251Ll654XImLxbt3737degxEbD1mdqxOATUwjpm1goijgIj/EzF/QIifdH/8MUtXp6NHj1PBgoXohRdeUIWTO3cemj9/ge43c2Oq6eXL/1DHjv1UATJlytSjnt2H0PZte7Sre5VHjx7Tgnl/U+3abShnjjLq4xXMX4X+XrbWNRJ+qP2TaEWs7Kv7/vFPF/JPSXL7u+++SytWrFKXRXdq2h2I2Hq0xzMYQQ2MY2atIOIoYpJGMEQrYkU6/AMA1apVk18RUtqYs2fPG3pvMz41DQm5R8eOnqSven5NqVLm85C0NxQsWI0mTfyDbt2643qeRGgfNtpoRey+/0mTJlVvr1u3QffiQwEitj9mdqxOATUwjpm14r4KIo6IWxqpUvy33P22WUmTMj+lTVWAUsexXb6IIuJly/72EC7DbdpaGSWumto17iLW1uPmzVu6/YwOiNj+mNmxOgXUwDhm1goijiIuadSs3oImjP+dHj9+TAP6jZA2fk+QpXzx4hWZ7/PVtzLPl1o8cuSE3C5dso4sS+Ma5aVPU1Bu79q1X5Yxx4+dVv8uIuK/Edsfv8+T+1FOnZZzdey1vmjlGomG0i8/T5f1+eIOSvbuOUgLFyyX9z15GX8Fh/N5jrJxvnBwHxHXqFHDQzzaOsWHuGpq17iLmC+Z6f6LRUmTJtPtZ3RAxPbH2+d3IIAaGMfMWkHEUcQljexZS1K9Ou2oaqUm1LxpV2nLlL6IS4CHZMrJmqm4vB/JKVW8NvXv9x39+++/Mr9w4Qq5WMTJE2coc4ai0lYwXxWZ/vbrHLkfd2GyiKdOmSWPycmXu6K6bPHClTLNlrmETH8eO02um8xh2fN9lSpeS+bjkjBHe2paoWPHTro6xYe4amrXaE9Nu++T0TMEELH9MbNjdQqogXHMrBVEHEVc0mARR0Q8oJEjxlGzJpEizpC2sGYtEvEePnxcnS/jGhEvXLBCRrccFjF3zizL8PBwaVswP1Le7lFGxMrfuYv45zFTZZohbSGZ8nufGdNFbovSpsQbEXtLXDW1a2ITsVEgYvtjZsfqFFAD45hZK4g4irikUbzoF+rtL7sMlCmfNs71WRkaNHCUzOf9vIKcCub06D5Elu3csV/m+TafVi5coCqtX7dV5rNnKSmnun+d/hd9lrUUzZsb+fUZDo+sc+csJ6ekORXK1leXLV2ymnJkL61KWkmDeu1lmtO1rE6tNnKb7yOuQMSegYiDAzM7VqeAGhjHzFpBxFH4Uxp1a7eV6d27IXTu7EXNUv8HIvYMRBwcmNmxOgXUwDhm1goijsKp0vBFIGLPQMTBgZkdq1NADYxjZq0g4iicKg1fBCL2DEQcHJjZsToF1MA4ZtYKIo7CqdLwRfwt4pLFasqHyFJ/mo8uX7qqXWw4Y8dMpUtRXx2LLcpjKR9cU+YzpY/89Lo2EHFwYGbH6hRQA+OYWSuIOIqYpKGEf57uu2E/y+3mTb+UKf9QgPJhqEYNOlLDeh0EDl/DmDv8mX/Mj7wDivwE9ZUr/8g6rVr2UL/a5J6ZM/5bn8MX9nBPtSrNZDpk8Gi1TXlMTuOGnWW6e9cBefyJE2aoy2KKv0XMKVqounqbv85Vvkx9+fBb9arNqVCBqtI+7Jsx8kMMSo35w228/61b9JCviilfA6tftz01adSZTp8+Jx9gGzJotHqMODN+m6ve7tZ1EM35c7Hc/vGHSWq7eyDi4MDMjtUpoAbGMbNWEHEUsUmDw594Hth/pNxWBDB3zlI6dfKsuk77tr3V23xxDU7D+h3VtuJFash0xfJ1Mi2Qt7JM+QIhUyfPktssYr5f/s4xh0U8eND3dPXqdbpx4xaN/Wkq3bt3Xz59zSNClnmXjv3pzOnzsj5/ApvTpVN/mZ48eUamscUOIlayds1mWrJ4tewXi5jDF0fh8EVRZvw+T12XjwmnWuWm8pUxfuHBIubvX7vHXcSdOvQVEX8/agIVK/zfNrgHIg4OzOxYnQJqYBwzawURRxGbNDjc6bMcmjbuIl8P4vAlKDmnT52TqbuI+fu87dp8pc7v3rVfHQGziPlrS3xfSjZv2iEjQhYxrzdq5HhZRzmdqly8Q5mvXbO1+redOvSjPLnKU/cvB8uB5EyfOlumiqxii11EvGP7Xtl3Ba2IlWSKWl/ZtwplG6jL4hLxlMkz1RHxqpUb1Xb3QMTBgZkdq1NADYxjZq0g4ihikwaHO/3Q0DD6+adpVDBf5EiWpcgoUnQXsZK0qSNlrVx9i8MiVkbDPLo9e+YCrVu7WRUxhy/owSJWTk0rF/SITsQN6neg6dP+pDqutkMHj0rb+HG/ydSuIi5e5L/vZSsiZvny/p0/f0lqqRUxf0+bl/MPRHCUfeNLfXI7n4WITsRcU17eo9sQmeefO+R599P77oGIgwMzO1angBoYx8xaQcRRxCYNjiJiDnfi69ZtUZeVj7rYRod2fdQ2XidLxmJyJS6+XvG5sxfUZcqpaf7A0IMHD2TdbVt3y+lmlgaPfnN+VkbW4Stm8fK+fYap98vhDynx37O8WMRKDh08JtMunQcYus40xwoR2zkQcXBgZsfqFFAD45hZK4g4CjOlEd1I2V/hU+JxBSL2DEQcHJjZsToF1MA4ZtYKIo7CqdLwRSBiz0DEwYGZHatTQA2MY2atIOIonCoNXwQi9gxEHByY2bE6BdTAOGbWCiKOwqnS8EUgYs9AxMGBmR2rU0ANjGNmrSDiKJwqDV8EIvYMRBwcmNmxOgXUwDhm1goijsKp0vBFIGLPQMTBgZkdq1NADYxjZq0g4iicKg1fxCwR5/qsNA3/dqz24WyfNGkKqv8UEHHgYmbH6hRQA+OYWSuIOAreyWDFLBEzs2YuksdYsmSV9rDaKtev3aS0aQvKtir/EBBxYGNmx+oUUAPjmFkr935Hu8x9nYAXsYJ7J+wtfOA2btysa7ea/v0HyLa1atXao90METN837W+aK2Kf+jQH7WH2JLs23uIGjXsKNuUJXNxWrVqg0c9+EIs2n0xCkRsf8zsWJ0CamAcM2sFEWvQSiuhtG/fnpIlS6ZrtxN169aTJ9eePftk3iwRM3zf/BiXL/9DU6bM9hiRly5Vh8b/8iudOvXfD2j4OsuWrqEuXQZQjuyl1cctU6ourV69SVcXX9QCIrY/ZnasTgE1MI6ZtYKITWD37r2mHjRf06VLV9neIUOG6pb5Gj5W/CtSWvFduHCJTpw4Q9OnzHKJua6HqL2hVatetGbNFjp79gJduXJN97haEnoqWgtEbH+c9D9qFqiBccysFfdVELGP4QMWEnJf12538uTJI9se25PB19y7FyqngLVC9Af8uGYdJ4jY/pjZsToF1MA4ZtYKIvYxixcvkRGmtt1JPPHEE/Tiiy/SnTshumX+ggV969YdOUV8/fpNnUSNwH/Ho2++H74/X412jQAR2x8zO1angBoYx8xaQcQ+xsyD5U927Ngl+5I5c2bdMhA3ELH9CZT/VW9ADYxjZq0gYh/CB+rWLe8+5GM3eCTJ+/X222/rloGYgYjtj5kdq1NADYxjZq0gYh/RuHET+uijj3TtgcLevfvkifj555/rlgE9ELH9MbNjdQqogXHMrBVE7APu3r1n6kGyE99/P1r2ddWq1bpl4D8gYvsTLP+zsYEaGMfMWkHEPuDpp5+mq1ev6doDmbx588oT86+/5uiWAYjYCZjZsToF1MA4ZtYKIvaSWbNm0/Tpv+nag4UjR47JEzRFik91y4IZiNj+mNmxOgXUwDglSpTQtfkKiNgL+HHxRI6Ev2bEZwa4HhcvXtItDzYgYvuD/92H9Mwzz+jagJ41a9bR4cNHde2+AiL2giZNmtK4ceN17cFO1qxZpZNjRo0arVseDEDE9gcifkhjxozFBzAN8MEHH+jafAlE7AUDBgykjBkz0okTp3TLQCRDh36tSvmVV16hr77qHeuTLVCAiO0PRBwJ6hA7fFEgs2sEEXtJWFiEXPxi/PgJVLlyFXr++edV8bjz0ksv0SeffEIFChSUUfT58xd19xUs8FehmjZtJqfFtHV6+eWX6eOPP6aCBQtS3779aPXqNVJj7X3YHYjY/pjduToJrsX+/Qd17cGOch0Fs/sgiNjPnD59ltq0aSPCSZQokU5ECkmTJqXmzVvQhg2b5EnA++jPSzTagZ07d8sIOn369LHWikmbNi316NGTtm7dbot6QcT2ByL2RHlhbLZ0nII/PwMEEduUy5ev0uTJU+iLL2pSqlSp6dVXX9XJR6F8+fI0ZsxPtHnzVjp58nTQ/iPx6Llfv/5UuHARSpEihZwK19ZK4bPPclCnTl1o7tz5Inz+gJkv6wYR2x9/dbJOg3++NXny5BQSck+3LFjYtGmLX58fEHEAcebMOVqwYCH16vUVlS5dmv73v3d0AmJYUPnzF3CJoDWNGzeBDh8+oruvYIJlyRco4Q+utGvXnooWLRajxPmT4enSpac6derSoEFD5HvU0X2aEiK2P/7saJ1IkSJFpUbB9IFU/jlW3ueuXb/ULTMTiDgI4V8lOnDgIC1fvpJ69+5DqVOn1gmHefLJJ0XmuXLlog4dOtKiRUvkPRPt/QUb/POJe/fupxUrVtLXX39NZcqUVb+6pSVJkiT0/vvvSw2bNWtOU6dOlw/3QcTWsH37DkqfPoPAx0e5rV0P/Ad/9oX7gp07d+mWBRLZs38mzwnuH7XLzAYiBjHCdVV+jvC3336ncuXKx/he7VNPPSXvMWXKlFlOqVv5E4p2wH1EfP9+mNSDX22PHv0jFStWXFc/Bf4JSpb6Cy+8QNWr16Bp0351dQw3dPcPEo72RdOnn+JiNHHBb9soZ4kOHDikW+40+Iyg+/yTTz7lckgF3Xr+AiIGPmXfvgPUsWMnypAhg2s0/T8ZEWplw/D38vjU+Lx5C+TUuBWvQs3EF6emDx48LNf2rlChgnzi/rXXXtNJROGNN96kGjVq0NixP9OuXbvp7Nlz8gJKe58gEvfaaZeB2OEzPFw3929+8BUG+fMp2nXtCm//unUbaPHipXKbf0deu44/gYiB5fDXmVg4/JWmnDlzyifGtaJh+GtNfJqMv7/Np4V5hKm9L7vgCxF7w9at22jChEnUpUtXKleuHL333nu6eirwB3P4bAe/LzZlylT5oEqgn9F49913Zd/t/ByyO/z1Qq4h/08qzyXtOnYkd+7c6vbyZ0K0y60AIgaO4fz5C7Rx4yb6/fcZVKVKVRkhaqXCsMgzZsxEpUuXoeHDv5OvNGnvy2ysFnF84Lcf9u8/QH//vVxG1LVr15URtrauCm+++Za8n1a5cmX65ptvafXqtZZ+VSyh8FkbbRuIP+7XTuC3VLTL7Yb2+axdbgUQMQg4+D1Z/kAVj3a+/vpbypw5i+6fj+EPoPCpc/5Od4sWLWnp0mW6+0ooThJxfOH68lsJFy9eptmz/6K6devJZwS09WX4Pe9nn31WLmjDXxnjURR/N157n8C5aI/5nj17devYBb42g3Z7zb58pREgYgBc8IfRKlWqLO9/xXaxlc8/z00DBw6mo0eP06VLV+S3qLX3xQSyiBMKn+5u3boL5c5dxFXjt+MkR44C1LRpWxo1ahxNn/5nwKOtlxXMnbtUt12xkStXITlWxYqVpxEjftYtDyYuXLisq6dRIGIAEgCPuOfNm0/du/cUgSvvOWrhUfdnn31GnTp1dsl+Bm3fvlM+RBWMImZSpsyn/fdGXOFOVlsrKyhevBY9fvxYu3lIHLly5R/ateuArp5GgYgBMAH3ETFf8GP27D/ltGz+/PmjHW1zG58iy5cvH7Vs2Uokz//c2vt1OhBx9FE6Yqu/PQARJyz8v7pu3ZZYRRobEDEAJhDfU9P8HL5x4yadOXNWPpBWrVp1Spw4sU7YDL/n+sYbb1DOnLlo4MBBrlfie3T3b1cg4ugDETs7EHEERAzsR3xFnBD4euTDhg2XD6O99NLL0f6aFcNCb9KkCc2fv1A+YHXz5m3TP+XMH+jStjEQcfTxt4hDQu7r2hiIOGGBiCMgYmA//CHihHD8+EkaP34i1a5dh3LkyCEC14qb4Q+t8VfE+FPnS5Ysk+uYa+8rNvg+0qRJo2uHiKMPd7Ivvvii7jgopEjxqet4VKH+/QfQX3/NpX379ssLKm19jTJ48BC5X+0LJog4YYGIIyBiYD/sKmKj8Gh71ao18r1i/srHO+9E/wMiSZI8Lz+CUb16dRo5chStX79B/Q1XBff7hYijT1wjYv4q3rp162nSpCnyoy786f3EiaM/A8J89NFHVKBAAapfvz59//0PtG3bDgoNDVfvr2bNWuq6P/44Rm2HiBMWiDgCIgb2w+kiNgp37iyJ3bv3ytXR8uXLr5MCw2Ln9SHi6BOXiOML3xef/eDLnfILJP7kvvaYuFOhQkX5O4g4YYGIIyBiYD+CRcQxoXTwPPJyb49LxJ079he8zYYN27RNhrNmzWZK/Wk+un8/VLso1uT6rIy2yXB8LeK4cJdwfEbEgwaMUo8RP7ftmgplG1C5MvW1zbEmNDSMvh85XttsKBBxBEQM7Eewi5hPZ2vbmLhEzDl+7LRMN23cQevWbqGTJ8/S9u171OVbt+6mR48e08w/5kvnyTly5AQtXriS7t27T4cPHaee3YfS+nVb1WWbNu2Q29f+uUEPHz6keyH3aOeOvdLG8+6ZN2+ZTCeM/12mK1dsoMuXrsrtLVt20cEDR+nff/+lq1evSduhg8fkMTZGyT8sLJxmzVwYdTuMZs6YL7djixUi5p9A1bbHJWIOb6eS3bv206KFK+T2uXMXXc/3O7Rm9UY6cfy0emz4O/cz/1ig/s2K5etprevFDmfL5p20f99hOQZLFq+ipUtWSzsfd17n6NGTdPdOiGzThfOXZNnOHfvo5IkzcpvPtPw5e5EcDyVjf5oq8/tc98vh27Nm/vf4B/YfoTl/LaEDruOoZMP6rfJ4/Pzh7Ny5T91Gfp4sXrRSXTe6QMQREDGwH8Eu4piIj4jTpS4onSiPTrmzvnHjFoW7JMcde9ZMxWWd4kW/kGnJYjVlmiWqfcK432TKHfyWzbtEENu37aHlf69VR8sF81WWaeOGnWSqhB9Xkfi8uUvpwYOHNHrURJkvUrCaiJbzeY6yMk2fpqBMP8taSqZlS9WVKadcmXoybdq4i9oWXfwt4piIj4j5wjSnTp2V20MHj6ZJE2bQ2bMXqVCBKnIf1as0k2UN63eQKS9nIfIxiYiIkDY+BhHhkbc5Dx48oD27D6jznH37DskxmDpllsxXKt9IJM/PjRHDf5G2PLnKq+vzh9gKF6jqeowHMp8pfRGZpkqR12Nd3kZ+AcXbM3/e39LG4mfJK6JnMV++/I88VmxnSCDiCIgY2A+IOHriI2Klw2QRc1o260aVKjaS2zlcfQKPfBhOz+5DZKoVceRPQT5wjaAfyciNRcydOodHWDyiypiusMy7hzvnNq7jM3LEOI/HYREr+arnN9JBL4kaLSkiHjzoe3UdljL/7fRps9W26OJEEZ86eVZO5fL+LViwXETLKVKoukwVEfMZBc6YHybT10N+8Kin8mKI8/2oCbR61UbasT3yTIWS6ETM4WP6ZZeBHvfnHj6jwuHj675OqxY91HVy5yxHv/w8XR1Rs4hXrdygPkf4+aH8LUQMEQOHARFHT1wi5lGLduSiiLht617UsX1fuT36+4ke62pFnDlDUVWw6VIXUO/DXcQcXodH2O5R7vfSpavSQbs/jruIeZm7xBURly/bQF2/bu02crte7bbqetHFiSLmpE1VQPavb+9hMYr499/myDo82tXW013E3NamVS91WZqU+emrXt+4+vcIaZsy2VPEnGyZS8iyXFFnJzhDXC+E+CyFcsynT/tL1uEzHRx3ES9csIJKl6itzrOIOaldz1NlO9Kmyi+3Q0LuqetpAxFHQMTAfkDE0ROXiP2ZvXsO0RfVW2ibLYmTRBzfKCPiQA5EHAERA/sBEUePnURspwSyiIMhEHEERAzsB0QcPRBx9IGInR2IOAIiBvYDIo4eiDj6QMTODkQcARED+wERRw9EHH0gYmcHIo6AiIH9gIijByKOPhCxswMRR0DEwH5AxNEDEUcfiNjZgYgjIGJgPyDi6OHOJDV/rxd4YCcRa7cNGAMihoiBzYCIY4b/X5VOx0r4esvaNquxWsQK2u2yA/Xq1afp03/TtdsNbS2NABEDYAIQccxAxDEDEccMRAwRAxAvIGL7wyLWtgH70qRJU5ozZ66uPRCAiAEwAYjY/kDEzgIihogBiBcQsf2BiJ0FRAwRAxAvIGL7AxE7C4gYIgYgXkDE9gcidhYQMUQMQLyAiO0PROwsIGKIGIB4ARHbm0uXrtC7776rawf25X//+59tvt7layBiAEwAIrY3mTJlom+/HaZrB/YlkM9gQMQAmIAREefPX4W++KIVMJlqVZtQhQq1qHSpKpQvXyF6ItETlCRJMt16wB5Ur9aMKleqT2XL1qCSJStSxoxZRMJlytTRrRsoQMQAmEBcIr579z6dP3+ZTpw4QwcPHgMa9u07RDNn/kX9+g10dVS1XZ1QanrppVfohReS0bPPJqGnnnpKOmcjvPPOO67+oQJ169adFi9eSjt27NY9HkgYW7bsoOnTZ1DfvgOpSpXqlClTFnrlldcoWbKXXC92nqdnnnmGnnzS+LFiXn/9DcqVKxc1bdqMvvnmW9q6dbvrsY7qHjvQgIgB8DFxiVjhzp0Q9R/QiVy+fJUuXrxMZ8+ep1On+EXFYZox4w9q1649FSpUiF577TVdRxsdiRIlErlyx50kSRKXdF+i3LnzUIsWLemnn8bSnj37dI8NYoZ/DYjfB79w4aLHsfnzzzk0aNBglzSrULp06eL1gkY5RokTJ6bnnnvO9aLoBXmfvWjRotSmTVuaNGkKbd68la5evabbHmAcbR+hABEDEE+MitgquLM8fvyka3S4i1auXE1TpkylXr2+ourVa1CWLFnp6aef1nXE0cEd8ltvvUVp0qSRUUzJkqWobdt2NH78BFq7dp1LBpd1jw084f6Lj8eJE6dcLzj20vr1G2jBgoX0ww8/UqdOnaly5SqUNm1aev7553X1jwk+fi+//Aq99977rr9NR3ny5KEyZcpQ69atadiw4bRw4WI6cOAQ3b8fptseYE8gYgDiiS9EzBLbsmUbzZr1Jw0ZMpRatmwlnXLevPnoww8/MtwxP/vsszL6YUny6b6BAwfR1KnTaOnSZbRr1x4Z0WofG0T2Kzya3Lx5C/3++wz67rsR1LlzF6pbtx4VK1bM9YIli4jO6HFgeETJo0g+hvyip0OHjnL6ddq06bRkyVLavn2HjF7DwiJ02wOCG4gYgHjAI5usWQpQt249qGrVqpQ1a1ZKkSIFJU+enF588UVXZ2xstPnmm29RgQIFqUWLFjRu3ARat24D7d69l44dOy6nhO/evad77GDmzJlztGLFSho79mfXyK+N64VHSfl09KefpnTV/n+uEeLLcupbW+fY+OCDD6hIkaLUsWNHGaHyi5dt23bQoUNH5PF4JBsScl+3LQD4GogYBBz8nOFRR2houMBSW7t2vWvUM5Jq165D77zzrq5Tjo1EiZ6gJ554gp588kn65JNP6P33U9Lw4d+JPLWPHWwotVbqzadDWWKLFi2moUO/dtW7Nn388ce6msYFv2fJNVfq/tFHH8mHsnr27CWndk+fPqvbFgCcCkQMLIE7bP7AyeHDR2j9+o3yvhZ/cIffN+NTgx9++KGuc44J/vDP++9/QBkzZqR8+fKLbPv27U+//vqbfCqTBaF9fG/wxalps+EXH3xa+vDho3L6ddmy5fJBK5Zj/foNZDTONWbRaesZE/ye8RtvvEkpU6ai7Nmzywe2+BRsnz795MM8q1evgSABSAAQMYgX165dlw+d8Ijnl1/GUffuPaRjL168BGXIkJFef/11XQceHfx+2nvvvScfAqpVqzZ17dqVRowYKbLgT2fyqMqu76X5WsR8+vPEiZO0ceMm+vPPv6QO/HWchg0bUZkyZSlz5sxy5SH+RKu2jjHB723yKDJXrs9dsqwuH7LiT9SOGzc+6ms+u+jcuQu2rTEAwQREHCRwp8vvsQ0bNkyu68ojIv5ACo+K+GsoRt9f409r5siRUz7Uwh07C5kFsm/fARkNBepl6twpVKASzZo1W4TZsWMnKlGiBH32WQ759Ov7778v71fGR5pc+9SpU1OpUqXk/c8xY8bSkiXLaMOGTfLVHv6AD4sfn4IFIDCBiG0Oj1x++WUcNW/ewtXZfyadNn99gUeU8Tmt+Pbbb1Pp0mXkU5zLl68UYfLpy3v3QuXUbaCOjM6fv0izZ/9Jffv2oypVqlKqVKl1NeT3I7X1io1kSV+mihUr0Vdf9aa//pojp4C5ljyyZVlyPfl5q90WAACIDojYx/BXSIyOhvg9Nxbkp59+Kp++LVy4iHyF4pdfxsv3NK9cuaq7/0CER9I8wtbWJzb41Osbb7whX/XJmDET5c6dW07B8qny6dN/pU2bNtPly1d0j+ULfH1qGgAQ3EDEPoQFwR8Q4isqaZeB6JkwYaJ87Wf+/IW6ZXYFIgYA+BKI2EewhHkUpm0HscN107bZHYgYAOBLIGIf4UShWA2fkuavwWjb7Q5EDADwJRCxj4CI48+iRUvkgvLadrsDEQMAfAlE7CMgYuPs3Llb+PHHn6hmzZrqvHY9uwIRAwB8CUTsBTdu3JSLvDMsYuW2dj3gyfLlK3Sfgj558pRuPbsCEQMAfAlE7CVaofBF6bXrAD3aummX2xmIGADgSyBiH+BUoViNU2sGEQMAfAlE7AOaNWsmQuEf49YuAzEzYcIk+VFzbbvdgYgBAL4EIvYRThzZgYQBEQMAfAlEDPwGX4v53LlLtHXrHlq2bA39+uscmjb1T/p7yVravn0/nTlzwfVEtP9VySBiAIAvgYhjgB/35s07dOzYWfrzz8XU96vhVKlSYylYfEibuiDVrNGSvhk8hhYtWk0XL1x1hGzi4saNO3TkyGlqWK+Dbp+Z1KkLUMYMRShLlhKUI0cZyp27AhUtWJ1qVGlObdt8Rf36DqcfR0+in36cQn17D6M2LXtInYoX/ULW5b/JmrUkZcxY1HVf+XX3z7Ro2s0l8L1ynLTbZyYQMQDAl3B/FvQi3rF9H3XrNljX0RcuXJ06tOtDP/4wmZYuWUUnTpzWbn6ciYiIoIMHjtL8ecvou+G/UIMGHSlvnooej5MqVT765puxrvWO6bbNDhw+dIL69B7usc0FClShli2606aNO7S77LesXbOZunTqT3nzVvLYtsGDf6Djx8/o9sNXQMQAAF8SlCKeOXMR5c8T2XmndNHty8G0ccM27ab5LRERD2jp0jXUonk3VSblyzagdeu267bdXwwaMErdlvr12tPmzTu1m23brFu7RUbXyvYPGzZWt3/eABEDAHxJ0Ih44IDvZWcLF6gqv8XrhFy8cFm2OVXKfLRo/grdPvmag/uPyuPVq92WQkLuaTfHsblz567rhU192bfJk2fq9ju+QMQAAF8SFCLmnSxVqo72oR2VrJlLyH5o981XtGjRndKkKah92IBL0ULV6ddf5+r2Pz5AxAAAXxLwIs6XrxLt2rlf+7COTNvWvSk0NFy3j76AnwjBEt5Xb+oIEQMAfEnAiziQBLNw/t+0YcN2unXL958SDqQ6xRXeVxbp/fthujoYASIGAPiSoBAxU8F1H05OtmwlZT9YxCwBrot2X71BqdOoEeO0Dx0wGdBvhLqfXENGWwcjQMQAAF8SFCLmbFy/Xe2EHz58qNkKe+bc2YuyvSlT5pNRMEcRcVhYhG5fvUGpU/8+w9Q68de1/v33X/dNclR42/kiIsr+jPlhsrRDxAAAOxE0IlZy7txFKlK4uto5d+7Unw4fOm65cMLDI2j37gOU5/MK6raVK9dAu5rpIlbC9Wje7Et1WwoVqEKbNu2gBw8eeKxnp4SHh9O+vYco12dl1O2uXq25djWIGABgK4JOxNqsWL5OrvSU8tN8auedKVNRatiwE/0wehLt2L6Xrl27of2zBOXixSv097K19O23P1HNL1rKSFd5zCyZi1OPHkPpzJnz2j/ziL9ErM3x46fpq6++9dhmpk7tNvTDD5Pkwh68XWaHv4q0ft0WGjVyPH3BNXTbFv6aV/t2feRMQmyBiAEAdiLoRRxbeFR4/twl2r/vMC1auIIGDRxFJYrV9BBRXLCovhv+M61auZEOHjxGN67f0j5MvGKViGPL48eP6cKFy7Rv3yGaPWshNW/6JWXKUFRXi4SSwzXCbdv6K5o2dTbt3r2fLrle0HhzBoPvEyIGANgF7pMgYgfFjiJ2WiBiAICdgIgdFojY+0DEAAA7ARE7LBCx94GIAQB2AiJ2WCBi7wMRAwDsBETssEDE3gciBgDYCYjYYYGIvQ9EDACwExCxwwIRex+IGABgJ4JWxJcvXaU/Zsyn1as2aRfFK0ePnNQ2GQ4/PnP82CmP+TOnY76oh79FrGwTY2ZWLF+vbTIcZfsePIi8dKkyH9N3jSFiAICdCFoRc5o16eoxfzvqes7RRbnWs5Lr12/KdOqUWR7tN254XrDj/r1Qj3n38NWqOBERD+inH6e4phEyf+TICdcBiX5b/C1iTtZMxdXb2v1jGXFu3vzvCcQCfPTokTqv1EqJsm5oaJjaVrN6S/V2dLkZ9biPH+vlmidXeZmuWb1ZriPOFxPh5Mxexn01NRAxAMBOQMRRqV61mUz5EoqKeHp2HyrTvn2GybRcmXp05PBxuVLWw4ePaPeu/R4i7tploExLFa8t01Qp/nvsxg07yXT4sLFqmyJiTtVKTYhFfPnyVapZI2YpWSni0d9PlGnhgtVkmj1LSZl+lrWkCHrnjr20Z/cBEfH8ecvkilt8JTJOhrSFZJpK8zjLlq6RqbuIs2aOfLy0qQtEzkc9/oXzl0Tq43751UPIiojv3AmRK6FlTF+ELl264trOquo67oGIAQB2AiKOijLSYxHzKU4etVWvGvmDAfPmLqX9+4/QoUPHRMRhYWEiGa2I8+epKNOhg0bLNE3K/Oqyxg06uv4uXJ3nuIu4Ts3WpIyIQ0Lu0bmzF9Rl7rFSxE0adZY6MBxFxJMn/kEhd++pIubw6XUe6Wd2jU7d/6Z0icgXKXwGgK/hvWvnPpmPTcRz5yyV6YYN29T7cj/trIrYJcYrV/5RR8QxjbIhYgCAnQhaEfP1o3NmL03DvvlJ5t1FzMmdq5x6ejidSwg9ug2RDlgrYl6/UP4qdOrUWTp29CR96RoVf56jrPydu4g5Fcp6/poSi7he7baULUsJOU3LIu7Yvo9rhFkqxp9qtFLEZ89coC6d+lOj+h1lPiYRV67YmDK5RqWcieN/d9VuMJUsXkvmFRHP+mMBdes6SH4jmH8R69ixU1S+bH15CyBjusJyhkIrYv7lJ651h3a96dGjx9LGSZe6oNSRjxMnbar81L5tb3UUrg1EDACwE0ErYivi/l5rQmOFiOMTZURs50DEAAA7ARE7LHYXsRMCEQMA7ARE7LBAxN4HIgYA2AmI2GGBiL0PRAwAsBMQscMCEXsfiBgAYCcgYocFIvY+EDEAwE5AxA4LROx9IGIAgJ0IeBFniPo+ayCEr4994sQZiNjLQMQAADsR8CI+deo8pUyZT/uwjgtfXMRdIGaIePOmHdqHDbjcvRMCEQMAbEXAi1ghU6YisrPbtu7RboJtw5dxrFurjWx39SrNVHkkVCBx0a5lT3ksvpRkoGXB/OWybzlzlvG6jhAxAMCXBI2I+X6482zSsJPsNFO7Zmu5vKJdwuLduWMfFS/6hbqNixat8BCH2QLg+2/UoKP6+OvWbvH4JSWnhK9zvWzZGnU/2rb9SlfH+/f5sqL6GsQFRAwA8CVBI2IF/qEBpSNesmQ1lSlTT+2smXbtetPkSX/Qzp375drGZoR/1GHTxu30009TqXq15h6P39o1Kt2+fY9OGgq+PiUdHXzdbeXxenX/2mP7OrTvQ6tWbdDukqXhFzDLlq6l1q0iR/QMvx3Rt+8I+REIbQ2Z0NBw3X4bBSIGAPiSoBOxwt2793SdM7Nz5z6aN3cZtXcJJ2P6oh4Sio60aQpSpkzF6LPspShTxqKUyiUA7Tpa+AclevX6mhYvWklHj5zUbYMW/iUofwhYS3Q1WrFiPbVq3kO3T1mylKCSJWtTvXrtaMyPk2nb1t2633BOSO7fD6XNG3fQ6FETqFGjTlS2bH3K7Kq39vH5eK1evZEuX7yq22Z3EjoKdgciBgD4Eu7DglLEWvhxohOPv2F58bYw2m20Et4elph2e6PjypVrdPnyP/Lbynv2HKQJE2ZQl84DqGrVplSmVF0qkKcS5chaitKlK0hp0xagXNnKUMG8lahEiVpUuXJj6t59ME2ZMlPez+f74FHt1avXdI8TF3z2w4w6QsQAAF8CERuAR6MsaZYk/zA9436K2wi8Pv8dj275B+x9MTKzA/fuhco+8b5p99kfKHXlmvrrrAFEDADwJRAx8AssSX7xERJyX17UMCxPhoWm3GaU5Sx5fi/XjFGtN0DEAABfAhEDEE8gYgCAL4GIAYgnEDEAwJdAxADEE4gYAOBLIGIA4glEDADwJRAxAPEEIgYA+BKIGIB4AhEDAHwJRAxAPIGIAQC+BCIGIJ5AxAAAX+IIEWuvKwyAlUDEAABfwv2KrUWswFdk0l7eEAArgYgBAL7AUSLm6woDYBf4cpza5ykAAMQXx4gYAAAACEQgYgAAAMBCIGIAAADAQiBiAAAAwEIgYgAAAMBCIGIAAADAQiBiAAAAwEIgYgAAAMBCLBex9vKBAAAAQLBhqYg5Dx8+VDcCAAAACFb8EYgYAAAAiAF/JFoRIwiCIAjin/w/t38FWJc1T+cAAAAASUVORK5CYII=>