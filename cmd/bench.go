package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// newBenchCmd handles `dbops bench ...`
// For now this is a placeholder for running pgbench/sysbench workloads.
func newBenchCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "bench",
		Short: "Run simple benchmark workloads against PostgreSQL/MySQL (coming soon)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return fmt.Errorf("bench command is not implemented yet; it will wrap pgbench/sysbench in a future version")
		},
	}
	return cmd
}


