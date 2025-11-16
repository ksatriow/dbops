package cmd

import (
	"github.com/kukuhsatriowibowo/dbops/internal/pkg/restore"
	"github.com/spf13/cobra"
)

// newRestoreCmd handles `dbops restore ...`
func newRestoreCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "restore",
		Short: "Restore PostgreSQL or MySQL from backups created by dbops",
	}

	postgres := &cobra.Command{
		Use:   "postgres",
		Short: "Restore a PostgreSQL database from backup",
		RunE: func(cmd *cobra.Command, args []string) error {
			file, _ := cmd.Flags().GetString("file")
			host, _ := cmd.Flags().GetString("host")
			port, _ := cmd.Flags().GetInt("port")
			user, _ := cmd.Flags().GetString("user")
			password, _ := cmd.Flags().GetString("password")
			db, _ := cmd.Flags().GetString("db")
			drop, _ := cmd.Flags().GetBool("drop-before")
			compression, _ := cmd.Flags().GetString("compression")
			encrypted, _ := cmd.Flags().GetBool("encrypted")
			key, _ := cmd.Flags().GetString("encrypt-key")

			return restore.RunPostgresRestore(restore.PostgresRestoreConfig{
				FilePath:   file,
				Host:       host,
				Port:       port,
				User:       user,
				Password:   password,
				DBName:     db,
				DropBefore: drop,
				Compressed: restore.CompressionAlgorithm(compression),
				Encrypted:  encrypted,
				EncryptKey: key,
			})
		},
	}
	addCommonRestoreFlags(postgres, "postgres")

	mysql := &cobra.Command{
		Use:   "mysql",
		Short: "Restore a MySQL database from backup",
		RunE: func(cmd *cobra.Command, args []string) error {
			file, _ := cmd.Flags().GetString("file")
			host, _ := cmd.Flags().GetString("host")
			port, _ := cmd.Flags().GetInt("port")
			user, _ := cmd.Flags().GetString("user")
			password, _ := cmd.Flags().GetString("password")
			db, _ := cmd.Flags().GetString("db")
			drop, _ := cmd.Flags().GetBool("drop-before")
			compression, _ := cmd.Flags().GetString("compression")
			encrypted, _ := cmd.Flags().GetBool("encrypted")
			key, _ := cmd.Flags().GetString("encrypt-key")

			return restore.RunMySQLRestore(restore.MySQLRestoreConfig{
				FilePath:   file,
				Host:       host,
				Port:       port,
				User:       user,
				Password:   password,
				DBName:     db,
				DropBefore: drop,
				Compressed: restore.CompressionAlgorithm(compression),
				Encrypted:  encrypted,
				EncryptKey: key,
			})
		},
	}
	addCommonRestoreFlags(mysql, "mysql")

	cmd.AddCommand(postgres, mysql)
	return cmd
}

func addCommonRestoreFlags(c *cobra.Command, engine string) {
	c.Flags().StringP("file", "f", "", "Path to backup file to restore from")
	_ = c.MarkFlagRequired("file")
	c.Flags().Bool("drop-before", false, "Drop and recreate database before restore")
	c.Flags().String("compression", "none", "Compression of backup file: none|gzip|zstd")
	c.Flags().Bool("encrypted", false, "Set if backup is encrypted with AES-256")
	c.Flags().String("encrypt-key", "", "Passphrase for AES-256 decryption")

	switch engine {
	case "postgres":
		c.Flags().String("host", "127.0.0.1", "PostgreSQL host")
		c.Flags().Int("port", 5432, "PostgreSQL port")
		c.Flags().String("user", "postgres", "PostgreSQL user")
		c.Flags().String("password", "", "PostgreSQL password")
		c.Flags().String("db", "", "PostgreSQL database name to restore into")
	case "mysql":
		c.Flags().String("host", "127.0.0.1", "MySQL host")
		c.Flags().Int("port", 3306, "MySQL port")
		c.Flags().String("user", "root", "MySQL user")
		c.Flags().String("password", "", "MySQL password")
		c.Flags().String("db", "", "MySQL database name to restore into")
	}
}


