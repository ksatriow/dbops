package cmd

import (
	"github.com/kukuhsatriowibowo/dbops/internal/pkg/ha"
	"github.com/spf13/cobra"
)

// newHACmd handles `dbops ha ...`
func newHACmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ha",
		Short: "High availability operations for PostgreSQL and MySQL",
	}

	postgres := &cobra.Command{
		Use:   "postgres",
		Short: "PostgreSQL HA management (Patroni, Repmgr, Stolon)",
	}

	// dbops ha postgres init
	initPg := &cobra.Command{
		Use:   "init",
		Short: "Initialize PostgreSQL HA cluster",
		RunE: func(cmd *cobra.Command, args []string) error {
			nodes, _ := cmd.Flags().GetInt("nodes")
			mode, _ := cmd.Flags().GetString("mode")
			return ha.RunPostgresInit(nodes, mode)
		},
	}
	initPg.Flags().Int("nodes", 3, "Number of nodes in the HA cluster")
	initPg.Flags().String("mode", "patroni", "HA mode: patroni|repmgr|stolon")
	postgres.AddCommand(initPg)

	// dbops ha postgres status
	statusPg := &cobra.Command{
		Use:   "status",
		Short: "Show PostgreSQL HA cluster status",
		RunE: func(cmd *cobra.Command, args []string) error {
			return ha.RunPostgresStatus()
		},
	}
	postgres.AddCommand(statusPg)

	mysql := &cobra.Command{
		Use:   "mysql",
		Short: "MySQL HA management (Group Replication, InnoDB Cluster, MHA, Orchestrator)",
	}

	// dbops ha mysql status --cluster prod-mysql
	statusMySQL := &cobra.Command{
		Use:   "status",
		Short: "Show MySQL HA cluster status",
		RunE: func(cmd *cobra.Command, args []string) error {
			cluster, _ := cmd.Flags().GetString("cluster")
			return ha.RunMySQLStatus(cluster)
		},
	}
	statusMySQL.Flags().String("cluster", "", "Cluster name/identifier")
	mysql.AddCommand(statusMySQL)

	cmd.AddCommand(postgres, mysql)

	return cmd
}


