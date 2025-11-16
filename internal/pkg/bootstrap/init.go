package bootstrap

import (
	"fmt"
	"os"
	"path/filepath"
)

// Options describe how to initialize a dbops-enabled project directory.
type Options struct {
	ProjectDir string
	WithDocker bool
	WithEnv    bool
}

// Init creates a basic directory structure and example config files
// in the given project directory. It is idempotent: existing files
// will not be overwritten.
func Init(opts Options) error {
	root := opts.ProjectDir
	if root == "" {
		root = "."
	}

	// Standard directories
	dirs := []string{
		filepath.Join(root, "configs"),
		filepath.Join(root, "scripts", "provisioning"),
		filepath.Join(root, "scripts", "backup"),
		filepath.Join(root, "scripts", "health"),
		filepath.Join(root, "scripts", "ha"),
		filepath.Join(root, "scripts", "docker"),
		filepath.Join(root, "migrations"),
	}

	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return fmt.Errorf("init: create dir %s: %w", d, err)
		}
	}

	// Example config files (only if not present)
	if err := writeIfNotExists(filepath.Join(root, "configs", "pg-default.yaml"), defaultPostgresConfig); err != nil {
		return err
	}
	if err := writeIfNotExists(filepath.Join(root, "configs", "mysql-default.yaml"), defaultMySQLConfig); err != nil {
		return err
	}

	// .env.example
	if opts.WithEnv {
		if err := writeIfNotExists(filepath.Join(root, ".env.example"), defaultEnvExample); err != nil {
			return err
		}
	}

	// Simple migrations README
	if err := writeIfNotExists(filepath.Join(root, "migrations", "README.md"), migrationsReadme); err != nil {
		return err
	}

	return nil
}

func writeIfNotExists(path, content string) error {
	if _, err := os.Stat(path); err == nil {
		// already exists, skip
		return nil
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

const defaultPostgresConfig = `# Example PostgreSQL setup configuration for dbops

postgres:
  version: "14"
  data_dir: "/var/lib/postgresql/14/main"
  listen_address: "0.0.0.0"
  port: 5432

  parameters:
    shared_buffers: "1GB"
    work_mem: "16MB"
    checkpoint_timeout: "10min"

  auth:
    superuser: "postgres"
    superuser_password: "CHANGE_ME"
    app_users:
      - username: "app_user"
        password: "CHANGE_ME"
        db: "app_db"
        privileges: "ALL"

  ssl:
    enabled: true
    cert_file: "/etc/postgresql/ssl/server.crt"
    key_file: "/etc/postgresql/ssl/server.key"
`

const defaultMySQLConfig = `# Example MySQL setup configuration for dbops

mysql:
  version: "8.0"
  data_dir: "/var/lib/mysql"
  bind_address: "0.0.0.0"
  port: 3306

  parameters:
    innodb_buffer_pool_size: "1G"
    max_connections: 200
    table_open_cache: 4000

  auth:
    root_password: "CHANGE_ME"
    app_users:
      - username: "app_user"
        password: "CHANGE_ME"
        db: "app_db"
        privileges: "ALL"

  secure_mode: true
`

const defaultEnvExample = `# Example environment variables for dbops-enabled project

PG_HOST=127.0.0.1
PG_PORT=5432
PG_USER=postgres
PG_PASSWORD=CHANGE_ME
PG_DB=app_db

MYSQL_HOST=127.0.0.1
MYSQL_PORT=3306
MYSQL_USER=root
MYSQL_PASSWORD=CHANGE_ME
MYSQL_DB=app_db

BACKUP_DEST=/backups
BACKUP_COMPRESSION=gzip
BACKUP_ENCRYPT=false
BACKUP_ENCRYPT_KEY=CHANGE_ME
`

const migrationsReadme = `# Database migrations

Place your SQL migration files here.

Suggested layout:
  migrations/
    postgres/
      001_init.sql
      002_add_table_x.sql
    mysql/
      001_init.sql
      002_add_table_y.sql

Tools such as Flyway or Liquibase can be pointed at these directories.
`


