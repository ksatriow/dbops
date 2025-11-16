package cmd

import (
	"github.com/kukuhsatriowibowo/dbops/internal/pkg/bootstrap"
	"github.com/spf13/cobra"
)

// newInitCmd handles `dbops init ...`
func newInitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize a dbops-ready project structure",
		RunE: func(cmd *cobra.Command, args []string) error {
			projectDir, _ := cmd.Flags().GetString("project-dir")
			withEnv, _ := cmd.Flags().GetBool("with-env")

			return bootstrap.Init(bootstrap.Options{
				ProjectDir: projectDir,
				WithDocker: true,
				WithEnv:    withEnv,
			})
		},
	}

	cmd.Flags().String("project-dir", ".", "Target project directory to initialize")
	cmd.Flags().Bool("with-env", true, "Generate .env.example file")

	return cmd
}


