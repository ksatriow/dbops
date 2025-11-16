package ha

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/kukuhsatriowibowo/dbops/internal/pkg/shell"
)

// RunPostgresInit initializes a PostgreSQL HA cluster using the provided
// Docker Compose stack under deployments/docker/postgres-ha.
// It currently assumes a 3-node topology (1 primary + 2 replicas + Pgpool).
func RunPostgresInit(nodes int, mode string) error {
	composeDir, err := resolveComposeDir("deployments/docker/postgres-ha")
	if err != nil {
		return err
	}

	if nodes != 0 && nodes != 3 {
		fmt.Printf("[dbops/ha/postgres/init] NOTE: docker-compose topology is fixed to 3 nodes; ignoring nodes=%d\n", nodes)
	}

	fmt.Printf("[dbops/ha/postgres/init] mode=%s dir=%s\n", mode, composeDir)
	fmt.Println("[dbops/ha/postgres/init] starting HA cluster via docker compose up -d ...")

	if err := shell.RunInDir(composeDir, "docker compose up -d"); err != nil {
		return fmt.Errorf("start postgres HA cluster: %w", err)
	}
	return nil
}

// RunPostgresStatus prints PostgreSQL HA cluster status by calling
// docker compose ps in the postgres-ha deployment directory.
func RunPostgresStatus() error {
	composeDir, err := resolveComposeDir("deployments/docker/postgres-ha")
	if err != nil {
		return err
	}

	fmt.Printf("[dbops/ha/postgres/status] docker-compose dir=%s\n", composeDir)
	return shell.RunInDir(composeDir, "docker compose ps")
}

// RunMySQLStatus prints MySQL HA cluster status using the mysql-ha Docker Compose stack.
// The cluster parameter is currently informational and can be used to distinguish
// multiple stacks in the future.
func RunMySQLStatus(cluster string) error {
	composeDir, err := resolveComposeDir("deployments/docker/mysql-ha")
	if err != nil {
		return err
	}

	if cluster == "" {
		cluster = "default"
	}

	fmt.Printf("[dbops/ha/mysql/status] cluster=%s docker-compose dir=%s\n", cluster, composeDir)
	return shell.RunInDir(composeDir, "docker compose ps")
}

// resolveComposeDir resolves a relative directory from the current working directory.
func resolveComposeDir(rel string) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get working directory: %w", err)
	}
	dir := filepath.Join(cwd, rel)
	if _, err := os.Stat(dir); err != nil {
		return "", fmt.Errorf("compose directory %s not found: %w", dir, err)
	}
	return dir, nil
}
