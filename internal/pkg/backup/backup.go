package backup

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/kukuhsatriowibowo/dbops/internal/pkg/shell"
)

// CompressionAlgorithm defines supported compression types.
type CompressionAlgorithm string

const (
	CompressionNone CompressionAlgorithm = "none"
	CompressionGzip CompressionAlgorithm = "gzip"
	CompressionZstd CompressionAlgorithm = "zstd"
)

// PostgresBackupConfig represents parameters for PostgreSQL backup.
// This engine shells out to pg_dump / pg_basebackup and optional gzip/zstd + AES-256 encryption.
type PostgresBackupConfig struct {
	Mode       string                // full|wal|incremental (currently only full is implemented)
	Dest       string                // directory
	S3Bucket   string                // reserved for future upload integration
	GCSBucket  string                // reserved for future upload integration
	Encrypt    bool                  // enable AES-256 encryption
	EncryptKey string                // passphrase for encryption (openssl)
	Compress   CompressionAlgorithm  // none|gzip|zstd
	Physical   bool                  // when true, use pg_basebackup instead of pg_dump

	Host     string // DB connection
	Port     int
	User     string
	Password string
	DBName   string
}

// MySQLBackupConfig represents parameters for MySQL backup.
type MySQLBackupConfig struct {
	Mode        string               // full|incremental
	Dest        string               // directory
	S3Bucket    string               // reserved
	GCSBucket   string               // reserved
	Encrypt     bool                 // AES-256
	EncryptKey  string               // passphrase
	Compress    CompressionAlgorithm // none|gzip|zstd
	Incremental bool                 // hint for incremental backups
	UseXtra     bool                 // when true, prefer xtrabackup for physical/incremental

	Host     string
	Port     int
	User     string
	Password string
	DBName   string
}

// RunPostgres executes a real PostgreSQL backup using pg_dump or pg_basebackup.
// It builds a command pipeline and executes it via bash.
func RunPostgres(cfg PostgresBackupConfig) error {
	if cfg.Dest == "" {
		return fmt.Errorf("postgres backup: --dest is required")
	}
	if cfg.Host == "" {
		cfg.Host = "127.0.0.1"
	}
	if cfg.Port == 0 {
		cfg.Port = 5432
	}
	if cfg.User == "" {
		cfg.User = "postgres"
	}
	if cfg.DBName == "" && !cfg.Physical {
		return fmt.Errorf("postgres backup: --db is required for logical backups")
	}

	if err := os.MkdirAll(cfg.Dest, 0o755); err != nil {
		return fmt.Errorf("postgres backup: create dest dir: %w", err)
	}

	ts := time.Now().UTC().Format("20060102-150405")
	var baseName string
	if cfg.Physical {
		baseName = fmt.Sprintf("pg_basebackup_%s", ts)
	} else {
		baseName = fmt.Sprintf("pg_dump_%s_%s", cfg.DBName, ts)
	}

	outPath := filepath.Join(cfg.Dest, baseName)
	var pipeline string

	if cfg.Physical {
		// pg_basebackup -h host -p port -U user -D - -Ft
		outPath += ".tar"
		pipeline = fmt.Sprintf("PGPASSWORD='%s' pg_basebackup -h %s -p %d -U %s -D - -Ft",
			cfg.Password, cfg.Host, cfg.Port, cfg.User)
	} else {
		// pg_dump -h host -p port -U user db
		outPath += ".sql"
		pipeline = fmt.Sprintf("PGPASSWORD='%s' pg_dump -h %s -p %d -U %s %s",
			cfg.Password, cfg.Host, cfg.Port, cfg.User, cfg.DBName)
	}

	// Compression
	switch cfg.Compress {
	case CompressionGzip:
		pipeline += " | gzip"
		outPath += ".gz"
	case CompressionZstd:
		pipeline += " | zstd"
		outPath += ".zst"
	case CompressionNone:
	default:
	}

	// Encryption (AES-256 via openssl)
	if cfg.Encrypt {
		if cfg.EncryptKey == "" {
			return fmt.Errorf("postgres backup: encryption enabled but no key provided")
		}
		pipeline += fmt.Sprintf(" | openssl enc -aes-256-cbc -salt -pass pass:'%s'", cfg.EncryptKey)
		outPath += ".enc"
	}

	pipeline += fmt.Sprintf(" > %s", shell.Escape(outPath))

	fmt.Printf("[dbops/backup/postgres] running: %s\n", pipeline)
	if err := shell.Run(pipeline); err != nil {
		return fmt.Errorf("postgres backup failed: %w", err)
	}

	fmt.Printf("[dbops/backup/postgres] backup created at %s\n", outPath)
	return nil
}

// RunMySQL executes a real MySQL backup using mysqldump or Percona XtraBackup.
func RunMySQL(cfg MySQLBackupConfig) error {
	if cfg.Dest == "" {
		return fmt.Errorf("mysql backup: --dest is required")
	}
	if cfg.Host == "" {
		cfg.Host = "127.0.0.1"
	}
	if cfg.Port == 0 {
		cfg.Port = 3306
	}
	if cfg.User == "" {
		cfg.User = "root"
	}

	if err := os.MkdirAll(cfg.Dest, 0o755); err != nil {
		return fmt.Errorf("mysql backup: create dest dir: %w", err)
	}

	ts := time.Now().UTC().Format("20060102-150405")

	// If XtraBackup is requested and mode incremental/full, prefer that path.
	if cfg.UseXtra && (cfg.Mode == "full" || cfg.Mode == "incremental") {
		return runMySQLXtraBackup(cfg, ts)
	}

	// Fallback to logical backup via mysqldump.
	if cfg.DBName == "" {
		return fmt.Errorf("mysql backup: --db is required for mysqldump")
	}

	baseName := fmt.Sprintf("mysqldump_%s_%s.sql", cfg.DBName, ts)
	outPath := filepath.Join(cfg.Dest, baseName)

	// mysqldump -h host -P port -u user -p'password' db
	pipeline := fmt.Sprintf("mysqldump -h %s -P %d -u %s -p'%s' %s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName)

	switch cfg.Compress {
	case CompressionGzip:
		pipeline += " | gzip"
		outPath += ".gz"
	case CompressionZstd:
		pipeline += " | zstd"
		outPath += ".zst"
	case CompressionNone:
	default:
	}

	if cfg.Encrypt {
		if cfg.EncryptKey == "" {
			return fmt.Errorf("mysql backup: encryption enabled but no key provided")
		}
		pipeline += fmt.Sprintf(" | openssl enc -aes-256-cbc -salt -pass pass:'%s'", cfg.EncryptKey)
		outPath += ".enc"
	}

	pipeline += fmt.Sprintf(" > %s", shell.Escape(outPath))

	fmt.Printf("[dbops/backup/mysql] running: %s\n", pipeline)
	if err := shell.Run(pipeline); err != nil {
		return fmt.Errorf("mysql backup failed: %w", err)
	}
	fmt.Printf("[dbops/backup/mysql] backup created at %s\n", outPath)
	return nil
}

// runMySQLXtraBackup executes Percona XtraBackup for MySQL physical/full or incremental backup.
func runMySQLXtraBackup(cfg MySQLBackupConfig, ts string) error {
	baseDir := filepath.Join(cfg.Dest, fmt.Sprintf("xtrabackup_%s", ts))
	// For simplicity, use a single backup dir per run.
	cmd := fmt.Sprintf("xtrabackup --backup --target-dir=%s --host=%s --port=%d --user=%s --password='%s'",
		shell.Escape(baseDir), cfg.Host, cfg.Port, cfg.User, cfg.Password)

	if cfg.Mode == "incremental" {
		// User is expected to provide previous backup dir via environment or a future flag.
		// For now we just document the behaviour.
		fmt.Println("[dbops/backup/mysql] NOTE: incremental mode with XtraBackup requires base-dir; please adjust command as needed.")
	}

	fmt.Printf("[dbops/backup/mysql] running XtraBackup: %s\n", cmd)
	if err := shell.Run(cmd); err != nil {
		return fmt.Errorf("xtrabackup failed: %w", err)
	}
	fmt.Printf("[dbops/backup/mysql] backup created at %s\n", baseDir)
	return nil
}

