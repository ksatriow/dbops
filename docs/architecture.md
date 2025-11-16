## DatabaseOps Toolkit - Architecture

```mermaid
flowchart LR
    subgraph UserEnv[User Environment]
        CLI[dbops CLI (Go)]
    end

    subgraph Provisioning[Provisioning]
        SetupEngine[Setup Engine\ninternal/pkg/setup]
        Scripts[Bash / OS Packages]
    end

    subgraph Backup[Backup Engine]
        BackupEngine[Backup Engine\ninternal/pkg/backup]
        Compress[Compression\n(gzip/zstd)]
        Encrypt[Encryption\n(AES-256 via openssl)]
        Storage[(Local / S3 / GCS / MinIO)]
    end

    subgraph Health[Health & Monitoring]
        HealthEngine[Health Engine\ninternal/pkg/health]
        Prom[Prometheus\nExporter Output]
    end

    subgraph HA[High Availability]
        HAEngine[HA Engine\ninternal/pkg/ha]
        HAManager[Patroni / Repmgr /\nStolon / Orchestrator]
    end

    subgraph Databases[Databases]
        PG[(PostgreSQL)]
        MySQL[(MySQL)]
    end

    CLI -->|setup postgres/mysql| SetupEngine
    SetupEngine --> Scripts
    Scripts --> PG
    Scripts --> MySQL

    CLI -->|backup postgres/mysql| BackupEngine
    BackupEngine --> PG
    BackupEngine --> MySQL
    BackupEngine --> Compress --> Encrypt --> Storage

    CLI -->|health postgres/mysql| HealthEngine
    HealthEngine --> PG
    HealthEngine --> MySQL
    HealthEngine --> Prom

    CLI -->|ha postgres/mysql| HAEngine
    HAEngine --> HAManager --> PG
    HAEngine --> HAManager --> MySQL
```

### Folder Layout (high level)

- `cmd/` – entrypoints untuk CLI (`dbops`) dan subcommands.
- `internal/pkg/setup` – provisioning (install, generate config `postgresql.conf`, `my.cnf`, dll.).
- `internal/pkg/backup` – backup engine (pg_dump, pg_basebackup, mysqldump, XtraBackup, kompresi, enkripsi).
- `internal/pkg/health` – health check & metrics exporter.
- `internal/pkg/ha` – operasi High Availability (inisiate cluster, status, dll.).
- `configs/` – contoh konfigurasi YAML.
- `docs/` – dokumentasi, diagram arsitektur, dll.


