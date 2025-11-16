package setup

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/kukuhsatriowibowo/dbops/internal/pkg/shell"
	"gopkg.in/yaml.v3"
)

// PostgresSetupConfig represents CLI-level options for PostgreSQL setup.
// ConfigPath points to a YAML file with detailed settings.
type PostgresSetupConfig struct {
	ConfigPath string
	Version    string
	Apply      bool // when true, execute commands instead of just printing
}

// MySQLSetupConfig represents CLI-level options for MySQL setup.
type MySQLSetupConfig struct {
	ConfigPath string
	Version    string
	Secure     bool
	Apply      bool
}

// postgresConfig models configs/pg-default.yaml.
type postgresConfig struct {
	Postgres struct {
		Version        string            `yaml:"version"`
		DataDir        string            `yaml:"data_dir"`
		ListenAddress  string            `yaml:"listen_address"`
		Port           int               `yaml:"port"`
		Parameters     map[string]string `yaml:"parameters"`
		Auth           pgAuthConfig      `yaml:"auth"`
		SSL            pgSSLConfig       `yaml:"ssl"`
	} `yaml:"postgres"`
}

type pgAuthConfig struct {
	Superuser         string       `yaml:"superuser"`
	SuperuserPassword string       `yaml:"superuser_password"`
	AppUsers          []pgAppUser  `yaml:"app_users"`
}

type pgAppUser struct {
	Username   string `yaml:"username"`
	Password   string `yaml:"password"`
	DB         string `yaml:"db"`
	Privileges string `yaml:"privileges"`
}

type pgSSLConfig struct {
	Enabled  bool   `yaml:"enabled"`
	CertFile string `yaml:"cert_file"`
	KeyFile  string `yaml:"key_file"`
}

// mysqlConfig models configs/mysql-default.yaml.
type mysqlConfig struct {
	MySQL struct {
		Version    string            `yaml:"version"`
		DataDir    string            `yaml:"data_dir"`
		BindAddr   string            `yaml:"bind_address"`
		Port       int               `yaml:"port"`
		Parameters map[string]any    `yaml:"parameters"`
		Auth       mysqlAuthConfig   `yaml:"auth"`
		SecureMode bool              `yaml:"secure_mode"`
	} `yaml:"mysql"`
}

type mysqlAuthConfig struct {
	RootPassword string         `yaml:"root_password"`
	AppUsers     []mysqlAppUser `yaml:"app_users"`
}

type mysqlAppUser struct {
	Username   string `yaml:"username"`
	Password   string `yaml:"password"`
	DB         string `yaml:"db"`
	Privileges string `yaml:"privileges"`
}

// osFamily is a simplified OS family classifier for package manager selection.
type osFamily string

const (
	osFamilyDebian osFamily = "debian"
	osFamilyRedHat osFamily = "redhat"
	osFamilyUnknown osFamily = "unknown"
)

// RunPostgres performs real PostgreSQL provisioning steps:
//   - install PostgreSQL via apt/yum (if Apply=true)
//   - generate postgresql.conf & pg_hba.conf based on YAML
//   - print SQL for user & DB creation (and optionally execute in future phases)
func RunPostgres(cfg PostgresSetupConfig) error {
	if cfg.ConfigPath == "" {
		return fmt.Errorf("postgres setup: --config is required")
	}

	rawCfg, err := loadPostgresConfig(cfg.ConfigPath)
	if err != nil {
		return err
	}

	version := cfg.Version
	if version == "" {
		version = rawCfg.Postgres.Version
	}
	if version == "" {
		return fmt.Errorf("postgres setup: version must be specified (flag or config)")
	}

	fmt.Printf("[dbops/setup/postgres] using config=%s version=%s apply=%v\n", cfg.ConfigPath, version, cfg.Apply)

	family := detectOSFamily()
	fmt.Printf("[dbops/setup/postgres] detected os_family=%s (GOOS=%s)\n", family, runtime.GOOS)

	// 1. Package installation
	installCmd := postgresInstallCommand(family, version)
	if installCmd != "" {
		if err := runStep("Install PostgreSQL packages", installCmd, cfg.Apply); err != nil {
			return err
		}
	} else {
		fmt.Println("[dbops/setup/postgres] WARN: could not determine install command for this OS, skipping package install")
	}

	// 2. Generate config files
	if err := generatePostgresConfigs(rawCfg); err != nil {
		return err
	}

	// 3. Print SQL for user/database creation
	printPostgresBootstrapSQL(rawCfg)

	fmt.Println("[dbops/setup/postgres] provisioning phase-1 completed (config & install).")
	return nil
}

// RunMySQL performs real MySQL provisioning steps:
//   - install MySQL server
//   - generate my.cnf
//   - print SQL for user & DB creation
func RunMySQL(cfg MySQLSetupConfig) error {
	if cfg.ConfigPath == "" {
		return fmt.Errorf("mysql setup: --config is required")
	}

	rawCfg, err := loadMySQLConfig(cfg.ConfigPath)
	if err != nil {
		return err
	}

	version := cfg.Version
	if version == "" {
		version = rawCfg.MySQL.Version
	}
	if version == "" {
		return fmt.Errorf("mysql setup: version must be specified (flag or config)")
	}

	fmt.Printf("[dbops/setup/mysql] using config=%s version=%s secure=%v apply=%v\n",
		cfg.ConfigPath, version, cfg.Secure, cfg.Apply)

	family := detectOSFamily()
	fmt.Printf("[dbops/setup/mysql] detected os_family=%s (GOOS=%s)\n", family, runtime.GOOS)

	installCmd := mysqlInstallCommand(family, version)
	if installCmd != "" {
		if err := runStep("Install MySQL server packages", installCmd, cfg.Apply); err != nil {
			return err
		}
	} else {
		fmt.Println("[dbops/setup/mysql] WARN: could not determine install command for this OS, skipping package install")
	}

	if err := generateMySQLConfig(rawCfg, cfg.Secure); err != nil {
		return err
	}

	printMySQLBootstrapSQL(rawCfg)

	fmt.Println("[dbops/setup/mysql] provisioning phase-1 completed (config & install).")
	return nil
}

// loadPostgresConfig reads and parses a YAML config file.
func loadPostgresConfig(path string) (*postgresConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read postgres config: %w", err)
	}
	var cfg postgresConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse postgres config: %w", err)
	}
	return &cfg, nil
}

// loadMySQLConfig reads and parses a YAML config file.
func loadMySQLConfig(path string) (*mysqlConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read mysql config: %w", err)
	}
	var cfg mysqlConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse mysql config: %w", err)
	}
	return &cfg, nil
}

// detectOSFamily inspects /etc/os-release to determine a coarse OS family.
func detectOSFamily() osFamily {
	if runtime.GOOS != "linux" {
		return osFamilyUnknown
	}

	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return osFamilyUnknown
	}
	content := string(data)
	lowered := strings.ToLower(content)

	switch {
	case strings.Contains(lowered, "ubuntu") ||
		strings.Contains(lowered, "debian"):
		return osFamilyDebian
	case strings.Contains(lowered, "centos") ||
		strings.Contains(lowered, "rocky") ||
		strings.Contains(lowered, "rhel") ||
		strings.Contains(lowered, "red hat"):
		return osFamilyRedHat
	default:
		return osFamilyUnknown
	}
}

// postgresInstallCommand returns a shell command suitable for installing PostgreSQL.
func postgresInstallCommand(family osFamily, version string) string {
	switch family {
	case osFamilyDebian:
		// Example: apt-get install -y postgresql-14 postgresql-client-14
		return fmt.Sprintf("apt-get update && apt-get install -y postgresql-%s postgresql-client-%s", version, version)
	case osFamilyRedHat:
		// For RHEL-like distros, package naming is less standardized across versions.
		return "yum install -y postgresql-server postgresql"
	default:
		return ""
	}
}

// mysqlInstallCommand returns a shell command for installing MySQL.
func mysqlInstallCommand(family osFamily, version string) string {
	switch family {
	case osFamilyDebian:
		return "apt-get update && apt-get install -y mysql-server"
	case osFamilyRedHat:
		return "yum install -y mysql-server"
	default:
		return ""
	}
}

// generatePostgresConfigs writes postgresql.conf and pg_hba.conf based on YAML settings.
func generatePostgresConfigs(cfg *postgresConfig) error {
	p := cfg.Postgres
	dataDir := p.DataDir
	if dataDir == "" {
		return fmt.Errorf("postgres data_dir must be set in config")
	}

	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return fmt.Errorf("create data_dir %s: %w", dataDir, err)
	}

	confPath := filepath.Join(dataDir, "postgresql.conf")
	hbaPath := filepath.Join(dataDir, "pg_hba.conf")

	var buf bytes.Buffer
	buf.WriteString("# Generated by dbops\n")
	if p.ListenAddress != "" {
		buf.WriteString(fmt.Sprintf("listen_addresses = '%s'\n", p.ListenAddress))
	}
	if p.Port != 0 {
		buf.WriteString(fmt.Sprintf("port = %d\n", p.Port))
	}
	for k, v := range p.Parameters {
		buf.WriteString(fmt.Sprintf("%s = '%s'\n", k, v))
	}
	if p.SSL.Enabled {
		buf.WriteString("ssl = on\n")
		if p.SSL.CertFile != "" {
			buf.WriteString(fmt.Sprintf("ssl_cert_file = '%s'\n", p.SSL.CertFile))
		}
		if p.SSL.KeyFile != "" {
			buf.WriteString(fmt.Sprintf("ssl_key_file = '%s'\n", p.SSL.KeyFile))
		}
	} else {
		buf.WriteString("ssl = off\n")
	}

	if err := os.WriteFile(confPath, buf.Bytes(), 0o600); err != nil {
		return fmt.Errorf("write postgresql.conf: %w", err)
	}

	// Minimal pg_hba.conf: allow local and app users via md5
	var hba bytes.Buffer
	hba.WriteString("# Generated by dbops\n")
	hba.WriteString("local   all             all                                     peer\n")
	hba.WriteString("host    all             all             127.0.0.1/32            md5\n")
	hba.WriteString("host    all             all             ::1/128                 md5\n")

	if err := os.WriteFile(hbaPath, hba.Bytes(), 0o600); err != nil {
		return fmt.Errorf("write pg_hba.conf: %w", err)
	}

	fmt.Printf("[dbops/setup/postgres] wrote %s and %s\n", confPath, hbaPath)
	return nil
}

// generateMySQLConfig writes a minimal my.cnf fragment for performance & binding.
func generateMySQLConfig(cfg *mysqlConfig, secure bool) error {
	m := cfg.MySQL
	dataDir := m.DataDir
	if dataDir == "" {
		return fmt.Errorf("mysql data_dir must be set in config")
	}

	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return fmt.Errorf("create data_dir %s: %w", dataDir, err)
	}

	confPath := "/etc/mysql/conf.d/dbops.cnf"
	if runtime.GOOS == "darwin" {
		// For local dev, fall back to project-local path.
		confPath = filepath.Join(".", "mysql-dbops.cnf")
	}

	var buf bytes.Buffer
	buf.WriteString("# Generated by dbops\n[mysqld]\n")
	if m.BindAddr != "" {
		buf.WriteString(fmt.Sprintf("bind-address = %s\n", m.BindAddr))
	}
	if m.Port != 0 {
		buf.WriteString(fmt.Sprintf("port = %d\n", m.Port))
	}

	for k, v := range m.Parameters {
		buf.WriteString(fmt.Sprintf("%s = %v\n", k, v))
	}

	if secure || m.SecureMode {
		buf.WriteString("symbolic-links = 0\n")
		buf.WriteString("local-infile = 0\n")
	}

	if err := os.WriteFile(confPath, buf.Bytes(), 0o600); err != nil {
		return fmt.Errorf("write mysql config %s: %w", confPath, err)
	}

	fmt.Printf("[dbops/setup/mysql] wrote %s\n", confPath)
	return nil
}

// printPostgresBootstrapSQL prints SQL statements for user & DB creation.
func printPostgresBootstrapSQL(cfg *postgresConfig) {
	a := cfg.Postgres.Auth
	fmt.Println("\n[dbops/setup/postgres] === Suggested bootstrap SQL (psql) ===")
	for _, u := range a.AppUsers {
		fmt.Printf("CREATE ROLE %s WITH LOGIN PASSWORD '%s';\n", u.Username, u.Password)
		fmt.Printf("CREATE DATABASE %s OWNER %s;\n", u.DB, u.Username)
		fmt.Printf("GRANT %s ON DATABASE %s TO %s;\n", u.Privileges, u.DB, u.Username)
	}
	fmt.Println("-- Run the above using: psql -U", a.Superuser, "-h <host> -p <port>")
}

// printMySQLBootstrapSQL prints SQL statements for MySQL user & DB creation.
func printMySQLBootstrapSQL(cfg *mysqlConfig) {
	a := cfg.MySQL.Auth
	fmt.Println("\n[dbops/setup/mysql] === Suggested bootstrap SQL (mysql) ===")
	for _, u := range a.AppUsers {
		fmt.Printf("CREATE DATABASE IF NOT EXISTS %s;\n", u.DB)
		fmt.Printf("CREATE USER IF NOT EXISTS '%s'@'%%' IDENTIFIED BY '%s';\n", u.Username, u.Password)
		fmt.Printf("GRANT %s ON %s.* TO '%s'@'%%';\n", u.Privileges, u.DB, u.Username)
	}
	fmt.Println("FLUSH PRIVILEGES;")
	fmt.Println("-- Run the above using: mysql -u root -p")
}

// runStep prints and optionally executes a shell command.
func runStep(name, cmd string, apply bool) error {
	fmt.Printf("[dbops/setup] step=%s\n", name)
	fmt.Printf("  command: %s\n", cmd)

	if !apply {
		fmt.Println("  (dry-run, not executing; use --apply to run)")
		return nil
	}

	if err := shell.Run(cmd); err != nil {
		return fmt.Errorf("step %s failed: %w", name, err)
	}
	return nil
}

