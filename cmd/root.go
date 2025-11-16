package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// newRootCmd makes the base CLI command `dbops`.
func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "dbops",
		Short: "DatabaseOps Toolkit - unified automation for PostgreSQL & MySQL",
		Long: `DatabaseOps Toolkit

Unified automation tool for PostgreSQL & MySQL setup, configuration,
backup, health check, and high availability.

Typical usage:
  dbops setup postgres --config configs/pg-default.yaml
  dbops backup mysql --mode full --s3-bucket my-bucket
  dbops health postgres --json
  dbops ha postgres init --nodes 3 --mode patroni`,
	}

	// Global flags can be added here if needed in the future

	// Register subcommands
	cmd.AddCommand(
		newInitCmd(),
		newSetupCmd(),
		newBackupCmd(),
		newRestoreCmd(),
		newHealthCmd(),
		newHACmd(),
		newTuneCmd(),
		newSecureCmd(),
		newMonitorCmd(),
		newMigrateCmd(),
		newBenchCmd(),
	)

	return cmd
}

// Execute is the main entry point called from main.go
func Execute() {
	if err := newRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}


