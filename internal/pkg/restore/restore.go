package restore

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/kukuhsatriowibowo/dbops/internal/pkg/shell"
)

// CompressionAlgorithm mirrors backup.CompressionAlgorithm but duplicated
// here to avoid a circular dependency.
type CompressionAlgorithm string

const (
	CompressionNone CompressionAlgorithm = "none"
	CompressionGzip CompressionAlgorithm = "gzip"
	CompressionZstd CompressionAlgorithm = "zstd"
)

type PostgresRestoreConfig struct {
	FilePath   string
	Host       string
	Port       int
	User       string
	Password   string
	DBName     string
	DropBefore bool

	Compressed CompressionAlgorithm
	Encrypted  bool
	EncryptKey string
}

type MySQLRestoreConfig struct {
	FilePath   string
	Host       string
	Port       int
	User       string
	Password   string
	DBName     string
	DropBefore bool

	Compressed CompressionAlgorithm
	Encrypted  bool
	EncryptKey string
}

// RunPostgresRestore restores a PostgreSQL database from a backup file.
// It supports plain SQL, gzip, and zstd, with optional AES-256 encryption.
func RunPostgresRestore(cfg PostgresRestoreConfig) error {
	if cfg.FilePath == "" {
		return fmt.Errorf("postgres restore: --file is required")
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
	if cfg.DBName == "" {
		return fmt.Errorf("postgres restore: --db is required")
	}

	inputCmd, err := buildInputPipeline(cfg.FilePath, cfg.Compressed, cfg.Encrypted, cfg.EncryptKey)
	if err != nil {
		return err
	}

	// Optional: drop & recreate database before restore.
	if cfg.DropBefore {
		if err := runPostgresDropCreateDB(cfg); err != nil {
			return err
		}
	}

	psqlTarget := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName)

	cmd := fmt.Sprintf("%s | PGPASSWORD='%s' psql \"%s\"",
		inputCmd, cfg.Password, psqlTarget)

	fmt.Printf("[dbops/restore/postgres] running: %s\n", cmd)
	return shell.Run(cmd)
}

// RunMySQLRestore restores a MySQL database from backup.
func RunMySQLRestore(cfg MySQLRestoreConfig) error {
	if cfg.FilePath == "" {
		return fmt.Errorf("mysql restore: --file is required")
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
	if cfg.DBName == "" {
		return fmt.Errorf("mysql restore: --db is required")
	}

	inputCmd, err := buildInputPipeline(cfg.FilePath, cfg.Compressed, cfg.Encrypted, cfg.EncryptKey)
	if err != nil {
		return err
	}

	baseCmd := fmt.Sprintf("mysql -h %s -P %d -u %s -p'%s' %s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName)

	// Optional: drop & recreate database before restore.
	if cfg.DropBefore {
		if err := runMySQLDropCreateDB(cfg); err != nil {
			return err
		}
	}

	cmd := fmt.Sprintf("%s | %s", inputCmd, baseCmd)
	fmt.Printf("[dbops/restore/mysql] running: %s\n", cmd)
	return shell.Run(cmd)
}

// buildInputPipeline builds a shell command that outputs plain SQL to stdout
// based on file extension, compression and encryption flags.
func buildInputPipeline(path string, compression CompressionAlgorithm, encrypted bool, key string) (string, error) {
	ext := strings.ToLower(filepath.Ext(path))
	cmd := ""

	switch compression {
	case CompressionGzip:
		cmd = fmt.Sprintf("gzip -dc %s", shell.Escape(path))
	case CompressionZstd:
		cmd = fmt.Sprintf("zstd -dc %s", shell.Escape(path))
	case CompressionNone:
		// If compression not specified, infer from extension.
		switch ext {
		case ".gz":
			cmd = fmt.Sprintf("gzip -dc %s", shell.Escape(path))
		case ".zst":
			cmd = fmt.Sprintf("zstd -dc %s", shell.Escape(path))
		default:
			cmd = fmt.Sprintf("cat %s", shell.Escape(path))
		}
	default:
		return "", fmt.Errorf("unsupported compression: %s", compression)
	}

	if encrypted {
		if key == "" {
			return "", fmt.Errorf("encryption enabled but no key provided")
		}
		cmd = fmt.Sprintf("%s | openssl enc -d -aes-256-cbc -salt -pass pass:'%s'", cmd, key)
	}

	return cmd, nil
}

func runPostgresDropCreateDB(cfg PostgresRestoreConfig) error {
	adminDB := "postgres"
	target := cfg.DBName

	psqlTarget := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, adminDB)

	cmd := fmt.Sprintf("PGPASSWORD='%s' psql \"%s\" -v ON_ERROR_STOP=1 -c 'DROP DATABASE IF EXISTS %s;' -c 'CREATE DATABASE %s;'",
		cfg.Password, psqlTarget, target, target)

	fmt.Printf("[dbops/restore/postgres] drop/create db: %s\n", cmd)
	return shell.Run(cmd)
}

func runMySQLDropCreateDB(cfg MySQLRestoreConfig) error {
	adminDB := "mysql"
	target := cfg.DBName

	cmd := fmt.Sprintf("mysql -h %s -P %d -u %s -p'%s' %s -e 'DROP DATABASE IF EXISTS %s; CREATE DATABASE %s;'",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, adminDB, target, target)

	fmt.Printf("[dbops/restore/mysql] drop/create db: %s\n", cmd)
	return shell.Run(cmd)
}


