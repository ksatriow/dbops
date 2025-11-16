package cmd

import (
	"github.com/kukuhsatriowibowo/dbops/internal/pkg/health"
	"github.com/spf13/cobra"
)

// newHealthCmd handles `dbops health ...`
func newHealthCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "health",
		Short: "Run health checks for PostgreSQL and MySQL",
	}

	postgres := &cobra.Command{
		Use:   "postgres",
		Short: "Health checks for PostgreSQL",
		RunE: func(cmd *cobra.Command, args []string) error {
			jsonOut, _ := cmd.Flags().GetBool("json")
			prometheus, _ := cmd.Flags().GetBool("export-prometheus")
			return health.CheckPostgres(health.Options{
				Driver:     "postgres",
				JSON:       jsonOut,
				Prometheus: prometheus,
				Host:       mustString(cmd, "host"),
				Port:       mustInt(cmd, "port"),
				User:       mustString(cmd, "user"),
				Password:   mustString(cmd, "password"),
				DBName:     mustString(cmd, "db"),
				SSLMode:    mustString(cmd, "sslmode"),
			})
		},
	}
	postgres.Flags().Bool("json", false, "Output health result as JSON")
	postgres.Flags().Bool("export-prometheus", false, "Output metrics in Prometheus text format")
	postgres.Flags().String("host", "127.0.0.1", "PostgreSQL host")
	postgres.Flags().Int("port", 5432, "PostgreSQL port")
	postgres.Flags().String("user", "postgres", "PostgreSQL user")
	postgres.Flags().String("password", "", "PostgreSQL password")
	postgres.Flags().String("db", "postgres", "PostgreSQL database name")
	postgres.Flags().String("sslmode", "disable", "PostgreSQL sslmode (disable|require|verify-full)")

	mysql := &cobra.Command{
		Use:   "mysql",
		Short: "Health checks for MySQL",
		RunE: func(cmd *cobra.Command, args []string) error {
			jsonOut, _ := cmd.Flags().GetBool("json")
			prometheus, _ := cmd.Flags().GetBool("export-prometheus")
			return health.CheckMySQL(health.Options{
				Driver:     "mysql",
				JSON:       jsonOut,
				Prometheus: prometheus,
				Host:       mustString(cmd, "host"),
				Port:       mustInt(cmd, "port"),
				User:       mustString(cmd, "user"),
				Password:   mustString(cmd, "password"),
				DBName:     mustString(cmd, "db"),
			})
		},
	}
	mysql.Flags().Bool("json", false, "Output health result as JSON")
	mysql.Flags().Bool("export-prometheus", false, "Output metrics in Prometheus text format")
	mysql.Flags().String("host", "127.0.0.1", "MySQL host")
	mysql.Flags().Int("port", 3306, "MySQL port")
	mysql.Flags().String("user", "root", "MySQL user")
	mysql.Flags().String("password", "", "MySQL password")
	mysql.Flags().String("db", "", "MySQL database name (optional for basic ping)")

	cmd.AddCommand(postgres, mysql)

	return cmd
}

// helper getters with default values already bound as flags
func mustString(cmd *cobra.Command, name string) string {
	v, _ := cmd.Flags().GetString(name)
	return v
}

func mustInt(cmd *cobra.Command, name string) int {
	v, _ := cmd.Flags().GetInt(name)
	return v
}



