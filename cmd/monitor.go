package cmd

import (
	"github.com/kukuhsatriowibowo/dbops/internal/pkg/monitor"
	"github.com/spf13/cobra"
)

// newMonitorCmd handles `dbops monitor ...`
func newMonitorCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "monitor",
		Short: "Monitoring helpers for PostgreSQL/MySQL",
	}

	pg := &cobra.Command{
		Use:   "postgres",
		Short: "Monitoring helpers for PostgreSQL",
	}

	pgSlow := &cobra.Command{
		Use:   "slow-queries",
		Short: "Show slow queries (current and historical) for PostgreSQL",
		RunE: func(cmd *cobra.Command, args []string) error {
			jsonOut, _ := cmd.Flags().GetBool("json")
			host, _ := cmd.Flags().GetString("host")
			port, _ := cmd.Flags().GetInt("port")
			user, _ := cmd.Flags().GetString("user")
			password, _ := cmd.Flags().GetString("password")
			db, _ := cmd.Flags().GetString("db")
			limit, _ := cmd.Flags().GetInt("limit")
			minDur, _ := cmd.Flags().GetInt("min-duration-ms")

			return monitor.PostgresSlowQueries(monitor.Options{
				JSON:          jsonOut,
				Host:          host,
				Port:          port,
				User:          user,
				Password:      password,
				DBName:        db,
				Limit:         limit,
				MinDurationMs: minDur,
			})
		},
	}
	addMonitorCommonFlags(pgSlow, "postgres")
	pg.AddCommand(pgSlow)

	my := &cobra.Command{
		Use:   "mysql",
		Short: "Monitoring helpers for MySQL",
	}

	mySlow := &cobra.Command{
		Use:   "slow-queries",
		Short: "Show slow queries (current and historical) for MySQL",
		RunE: func(cmd *cobra.Command, args []string) error {
			jsonOut, _ := cmd.Flags().GetBool("json")
			host, _ := cmd.Flags().GetString("host")
			port, _ := cmd.Flags().GetInt("port")
			user, _ := cmd.Flags().GetString("user")
			password, _ := cmd.Flags().GetString("password")
			db, _ := cmd.Flags().GetString("db")
			limit, _ := cmd.Flags().GetInt("limit")
			minDur, _ := cmd.Flags().GetInt("min-duration-ms")

			return monitor.MySQLSlowQueries(monitor.Options{
				JSON:          jsonOut,
				Host:          host,
				Port:          port,
				User:          user,
				Password:      password,
				DBName:        db,
				Limit:         limit,
				MinDurationMs: minDur,
			})
		},
	}
	addMonitorCommonFlags(mySlow, "mysql")
	my.AddCommand(mySlow)

	cmd.AddCommand(pg, my)
	return cmd
}

func addMonitorCommonFlags(c *cobra.Command, engine string) {
	c.Flags().Bool("json", false, "Output as JSON")
	c.Flags().Int("limit", 10, "Maximum number of queries to show")
	c.Flags().Int("min-duration-ms", 500, "Minimum duration (ms) for a query to be considered slow")

	switch engine {
	case "postgres":
		c.Flags().String("host", "127.0.0.1", "PostgreSQL host")
		c.Flags().Int("port", 5432, "PostgreSQL port")
		c.Flags().String("user", "postgres", "PostgreSQL user")
		c.Flags().String("password", "", "PostgreSQL password")
		c.Flags().String("db", "postgres", "PostgreSQL database name")
	case "mysql":
		c.Flags().String("host", "127.0.0.1", "MySQL host")
		c.Flags().Int("port", 3306, "MySQL port")
		c.Flags().String("user", "root", "MySQL user")
		c.Flags().String("password", "", "MySQL password")
		c.Flags().String("db", "", "MySQL database name (optional)")
	}
}
