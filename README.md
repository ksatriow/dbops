## DatabaseOps Toolkit (dbops)

Unified automation CLI for PostgreSQL & MySQL setup, backup, health check, and HA.

### 1. Build & Prasyarat

```bash
# Masuk ke root repository dbops
cd path/ke/dbops
go mod tidy   # jalankan di mesin lokal kamu
go build -o dbops
```

**Prasyarat eksternal (di server/VM tempat dbops dijalankan):**

- PostgreSQL tools: `pg_dump`, `pg_basebackup`
- MySQL tools: `mysqldump`, (opsional) `xtrabackup`
- Tools kompresi: `gzip`, `zstd`
- Enkripsi: `openssl`

Pastikan tools di atas ada di `PATH` user yang menjalankan `dbops`.

### 2. Inisialisasi Proyek (`init`)

Kalau kamu ingin menggunakan `dbops` untuk bootstrap struktur standar di sebuah folder proyek aplikasi:

```bash
# Inisialisasi di direktori saat ini
./dbops init

# Atau target direktori lain
./dbops init --project-dir ./my-service
```

Yang dilakukan:
- Membuat struktur direktori dasar:
  - `configs/`
  - `scripts/provisioning`, `scripts/backup`, `scripts/health`, `scripts/ha`, `scripts/docker`
  - `migrations/`
- Meng-generate contoh:
  - `configs/pg-default.yaml`
  - `configs/mysql-default.yaml`
  - `.env.example`
  - `migrations/README.md`

> Di repo `dbops` sendiri struktur ini sudah ada, tapi `dbops init` berguna untuk proyek lain yang ingin memanfaatkan toolkit ini.

### 3. Provisioning (Setup)

#### PostgreSQL

```bash
# Dry-run: hanya print rencana instalasi & generate config
sudo ./dbops setup postgres \
  --config configs/pg-default.yaml

# Apply: jalankan instalasi paket (apt/yum) dan generate config
sudo ./dbops setup postgres \
  --config configs/pg-default.yaml \
  --version 14 \
  --apply
```

Yang dilakukan:
- Deteksi OS (Ubuntu/Debian vs CentOS/Rocky/RHEL).
- Menyiapkan perintah instalasi PostgreSQL (`apt-get`/`yum`).
- Meng-generate `postgresql.conf` & `pg_hba.conf` sesuai `configs/pg-default.yaml`.
- Mencetak SQL untuk pembuatan user & database (kamu eksekusi manual dengan `psql`).

#### MySQL

```bash
# Dry-run
sudo ./dbops setup mysql \
  --config configs/mysql-default.yaml \
  --version 8.0

# Apply
sudo ./dbops setup mysql \
  --config configs/mysql-default.yaml \
  --version 8.0 \
  --secure \
  --apply
```

Yang dilakukan:
- Instalasi paket MySQL.
- Generate konfigurasi `my.cnf` (fragment performance & secure mode).
- Mencetak SQL untuk pembuatan database & user aplikasi.

### 4. Backup Engine

#### PostgreSQL Backup

Logical backup (pg_dump) dengan kompresi & enkripsi:

```bash
./dbops backup postgres \
  --mode full \
  --dest /backups/postgres \
  --host 127.0.0.1 \
  --port 5432 \
  --user postgres \
  --password YOUR_PG_PASSWORD \
  --db app_db \
  --compression gzip \
  --encrypt \
  --encrypt-key YOUR_STRONG_PASSPHRASE
```

Physical backup (pg_basebackup):

```bash
./dbops backup postgres \
  --mode full \
  --physical \
  --dest /backups/postgres \
  --host 127.0.0.1 \
  --port 5432 \
  --user replicator \
  --password REPL_PASSWORD \
  --compression zstd \
  --encrypt \
  --encrypt-key YOUR_STRONG_PASSPHRASE
```

#### MySQL Backup

Logical backup (mysqldump):

```bash
./dbops backup mysql \
  --mode full \
  --dest /backups/mysql \
  --host 127.0.0.1 \
  --port 3306 \
  --user root \
  --password YOUR_MYSQL_PASSWORD \
  --db app_db \
  --compression gzip \
  --encrypt \
  --encrypt-key YOUR_STRONG_PASSPHRASE
```

Physical/incremental backup (Percona XtraBackup):

```bash
./dbops backup mysql \
  --mode full \
  --xtrabackup \
  --dest /backups/mysql-xtrabackup \
  --host 127.0.0.1 \
  --port 3306 \
  --user root \
  --password YOUR_MYSQL_PASSWORD
```

### 5. Health Check & Prometheus

#### PostgreSQL Health

```bash
# Output human-readable
./dbops health postgres \
  --host 127.0.0.1 \
  --port 5432 \
  --user postgres \
  --password YOUR_PG_PASSWORD \
  --db app_db

# Output JSON
./dbops health postgres \
  --host 127.0.0.1 \
  --port 5432 \
  --user postgres \
  --password YOUR_PG_PASSWORD \
  --db app_db \
  --json

# Output Prometheus metrics
./dbops health postgres \
  --host 127.0.0.1 \
  --port 5432 \
  --user postgres \
  --password YOUR_PG_PASSWORD \
  --db app_db \
  --export-prometheus
```

Metrik yang dicek:
- Koneksi & latency (`connection_latency_ms`)
- Latency query sederhana (`query_latency_ms`)
- `replication_lag_bytes` (jika ada replika)

#### MySQL Health

```bash
./dbops health mysql \
  --host 127.0.0.1 \
  --port 3306 \
  --user root \
  --password YOUR_MYSQL_PASSWORD \
  --db app_db \
  --json
```

Metrik yang dicek:
- Koneksi & latency
- Latency query sederhana
- (Jika replika) mencoba membaca info delay dari `SHOW SLAVE STATUS`

### 6. High Availability (kerangka)

Saat ini CLI sudah menyediakan kerangka command:

```bash
# ./dbops ha postgres init --nodes 3 --mode patroni
# ./dbops ha postgres status
# ./dbops ha mysql status --cluster prod-mysql
```

Implementasi HA engine masih minimal (stub status & init); bisa dikembangkan ke Patroni/Repmgr/Stolon/Orchestrator sesuai kebutuhan.

### 7. Arsitektur & Desain Folder

Detail arsitektur dan struktur folder ada di `docs/architecture.md` (termasuk diagram Mermaid).

Ringkas:

- `cmd/` – command CLI.
- `internal/pkg/setup` – provisioning.
- `internal/pkg/backup` – backup engine + kompresi + enkripsi.
- `internal/pkg/health` – health check + output JSON/Prometheus.
- `internal/pkg/ha` – operasi HA.
- `configs/` – contoh konfigurasi YAML.
- `docs/` – dokumentasi & diagram.

### 8. Deployment dengan Docker Compose

Repo ini juga menyediakan contoh `docker-compose` untuk cepat menjalankan PostgreSQL/MySQL, baik single node maupun HA cluster (berbasis image resmi & Bitnami).

#### PostgreSQL Single

File: `deployments/docker/postgres-single/docker-compose.yml`

```bash
cd path/ke/dbops/deployments/docker/postgres-single
docker compose up -d
```

Akses:
- Host: `localhost`
- Port: `5432`
- User: `postgres`
- Password: `postgres`
- DB: `app_db`

#### PostgreSQL HA (primary + 2 replica + Pgpool)

File: `deployments/docker/postgres-ha/docker-compose.yml`

```bash
cd path/ke/dbops/deployments/docker/postgres-ha
docker compose up -d
```

Akses:
- Pgpool (load balancer): `localhost:6432`
- Direct primary: `localhost:5432`
- Replica: `localhost:5433`, `localhost:5434`

Creds default (dev only, jangan dipakai di produksi):
- User: `postgres`
- Password: `postgres`
- DB: `app_db`

#### MySQL Single

File: `deployments/docker/mysql-single/docker-compose.yml`

```bash
cd path/ke/dbops/deployments/docker/mysql-single
docker compose up -d
```

Akses:
- Host: `localhost`
- Port: `3306`
- Root password: `rootpassword`
- App user: `app_user` / `app_password`
- DB: `app_db`

#### MySQL HA (primary + 2 replica + ProxySQL)

File: `deployments/docker/mysql-ha/docker-compose.yml`

```bash
cd path/ke/dbops/deployments/docker/mysql-ha
docker compose up -d
```

Akses:
- ProxySQL (client): `localhost:6033`
- ProxySQL admin: `localhost:6032` (user/pass: `admin/admin`)
- Primary langsung: `localhost:3306`
- Replica: `localhost:3307`, `localhost:3308`

Creds default (dev only):
- Root: `root` / `rootpassword`
- App user: `app_user` / `app_password`
- DB: `app_db`

### 9. Restore dari Backup

#### PostgreSQL Restore

```bash
./dbops restore postgres \
  --file /backups/postgres/pg_dump_app_db_20250101-000000.sql.gz \
  --host 127.0.0.1 \
  --port 5432 \
  --user postgres \
  --password YOUR_PG_PASSWORD \
  --db app_db \
  --compression gzip \
  --drop-before
```

#### MySQL Restore

```bash
./dbops restore mysql \
  --file /backups/mysql/mysqldump_app_db_20250101-000000.sql.gz \
  --host 127.0.0.1 \
  --port 3306 \
  --user root \
  --password YOUR_MYSQL_PASSWORD \
  --db app_db \
  --compression gzip \
  --drop-before
```

> Untuk file terenkripsi (`*.enc`) kamu bisa gunakan flag `--encrypted --encrypt-key ...` dengan pola yang sama seperti backup.


