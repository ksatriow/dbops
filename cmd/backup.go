package cmd

import (
	"github.com/kukuhsatriowibowo/dbops/internal/pkg/backup"
	"github.com/spf13/cobra"
)

// newBackupCmd handles `dbops backup ...`
func newBackupCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "backup",
		Short: "Run logical or physical backups for PostgreSQL and MySQL",
	}

	postgres := &cobra.Command{
		Use:   "postgres",
		Short: "Backup PostgreSQL (logical/physical)",
		RunE: func(cmd *cobra.Command, args []string) error {
			mode, _ := cmd.Flags().GetString("mode")
			dest, _ := cmd.Flags().GetString("dest")
			s3Bucket, _ := cmd.Flags().GetString("s3-bucket")
			gcsBucket, _ := cmd.Flags().GetString("gcs-bucket")
			encrypt, _ := cmd.Flags().GetBool("encrypt")
			encryptKey, _ := cmd.Flags().GetString("encrypt-key")
			compress, _ := cmd.Flags().GetString("compression")
			physical, _ := cmd.Flags().GetBool("physical")

			host, _ := cmd.Flags().GetString("host")
			port, _ := cmd.Flags().GetInt("port")
			user, _ := cmd.Flags().GetString("user")
			password, _ := cmd.Flags().GetString("password")
			db, _ := cmd.Flags().GetString("db")

			return backup.RunPostgres(backup.PostgresBackupConfig{
				Mode:       mode,
				Dest:       dest,
				S3Bucket:   s3Bucket,
				GCSBucket:  gcsBucket,
				Encrypt:    encrypt,
				EncryptKey: encryptKey,
				Compress:   backup.CompressionAlgorithm(compress),
				Physical:   physical,
				Host:       host,
				Port:       port,
				User:       user,
				Password:   password,
				DBName:     db,
			})
		},
	}
	postgres.Flags().String("mode", "full", "Backup mode: full|incremental|wal")
	postgres.Flags().String("dest", "", "Local destination directory for backup")
	postgres.Flags().String("s3-bucket", "", "S3 bucket name")
	postgres.Flags().String("gcs-bucket", "", "GCS bucket name")
	postgres.Flags().Bool("encrypt", false, "Encrypt backup with AES-256")
	postgres.Flags().String("encrypt-key", "", "Passphrase for AES-256 encryption (use env var in production)")
	postgres.Flags().String("compression", "gzip", "Compression: none|gzip|zstd")
	postgres.Flags().Bool("physical", false, "Use pg_basebackup for physical backup instead of pg_dump")

	postgres.Flags().String("host", "127.0.0.1", "PostgreSQL host")
	postgres.Flags().Int("port", 5432, "PostgreSQL port")
	postgres.Flags().String("user", "postgres", "PostgreSQL user")
	postgres.Flags().String("password", "", "PostgreSQL password")
	postgres.Flags().String("db", "", "PostgreSQL database name (for logical backups)")

	mysql := &cobra.Command{
		Use:   "mysql",
		Short: "Backup MySQL (logical/physical)",
		RunE: func(cmd *cobra.Command, args []string) error {
			mode, _ := cmd.Flags().GetString("mode")
			dest, _ := cmd.Flags().GetString("dest")
			s3Bucket, _ := cmd.Flags().GetString("s3-bucket")
			gcsBucket, _ := cmd.Flags().GetString("gcs-bucket")
			encrypt, _ := cmd.Flags().GetBool("encrypt")
			incremental, _ := cmd.Flags().GetBool("incremental")
			encryptKey, _ := cmd.Flags().GetString("encrypt-key")
			compress, _ := cmd.Flags().GetString("compression")
			useXtra, _ := cmd.Flags().GetBool("xtrabackup")

			host, _ := cmd.Flags().GetString("host")
			port, _ := cmd.Flags().GetInt("port")
			user, _ := cmd.Flags().GetString("user")
			password, _ := cmd.Flags().GetString("password")
			db, _ := cmd.Flags().GetString("db")

			return backup.RunMySQL(backup.MySQLBackupConfig{
				Mode:        mode,
				Dest:        dest,
				S3Bucket:    s3Bucket,
				GCSBucket:   gcsBucket,
				Encrypt:     encrypt,
				EncryptKey:  encryptKey,
				Compress:    backup.CompressionAlgorithm(compress),
				Incremental: incremental,
				UseXtra:     useXtra,
				Host:        host,
				Port:        port,
				User:        user,
				Password:    password,
				DBName:      db,
			})
		},
	}
	mysql.Flags().String("mode", "full", "Backup mode: full|incremental")
	mysql.Flags().String("dest", "", "Local destination directory for backup")
	mysql.Flags().String("s3-bucket", "", "S3 bucket name")
	mysql.Flags().String("gcs-bucket", "", "GCS bucket name")
	mysql.Flags().Bool("encrypt", false, "Encrypt backup with AES-256")
	mysql.Flags().Bool("incremental", false, "Use incremental backup if supported")
	mysql.Flags().String("encrypt-key", "", "Passphrase for AES-256 encryption (use env var in production)")
	mysql.Flags().String("compression", "gzip", "Compression: none|gzip|zstd")
	mysql.Flags().Bool("xtrabackup", false, "Use Percona XtraBackup for physical/incremental backups")

	mysql.Flags().String("host", "127.0.0.1", "MySQL host")
	mysql.Flags().Int("port", 3306, "MySQL port")
	mysql.Flags().String("user", "root", "MySQL user")
	mysql.Flags().String("password", "", "MySQL password")
	mysql.Flags().String("db", "", "MySQL database name (for mysqldump)")

	cmd.AddCommand(postgres, mysql)

	return cmd
}
