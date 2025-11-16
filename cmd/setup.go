package cmd

import (
	"github.com/kukuhsatriowibowo/dbops/internal/pkg/setup"
	"github.com/spf13/cobra"
)

// newSetupCmd handles `dbops setup ...`
func newSetupCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "setup",
		Short: "Database setup & provisioning for PostgreSQL and MySQL",
	}

	// dbops setup postgres
	postgres := &cobra.Command{
		Use:   "postgres",
		Short: "Setup and provision PostgreSQL",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, _ := cmd.Flags().GetString("config")
			version, _ := cmd.Flags().GetString("version")
			apply, _ := cmd.Flags().GetBool("apply")
			return setup.RunPostgres(setup.PostgresSetupConfig{
				ConfigPath: cfg,
				Version:    version,
				Apply:      apply,
			})
		},
	}
	postgres.Flags().StringP("config", "c", "", "Path to PostgreSQL setup config file (YAML)")
	postgres.Flags().String("version", "", "PostgreSQL version (e.g. 14)")
	postgres.Flags().Bool("apply", false, "Execute provisioning steps (default: dry-run)")

	// dbops setup mysql
	mysql := &cobra.Command{
		Use:   "mysql",
		Short: "Setup and provision MySQL",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, _ := cmd.Flags().GetString("config")
			version, _ := cmd.Flags().GetString("version")
			secure, _ := cmd.Flags().GetBool("secure")
			apply, _ := cmd.Flags().GetBool("apply")
			return setup.RunMySQL(setup.MySQLSetupConfig{
				ConfigPath: cfg,
				Version:    version,
				Secure:     secure,
				Apply:      apply,
			})
		},
	}
	mysql.Flags().StringP("config", "c", "", "Path to MySQL setup config file (YAML)")
	mysql.Flags().String("version", "", "MySQL version (e.g. 8.0)")
	mysql.Flags().Bool("secure", true, "Enable secure mode (recommended)")
	mysql.Flags().Bool("apply", false, "Execute provisioning steps (default: dry-run)")

	cmd.AddCommand(postgres, mysql)

	return cmd
}
