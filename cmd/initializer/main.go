package main

import (
	"template-service/internal/infrastructure/database/migrations"
	"template-service/pkg/tooling"
	"log"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "template",
	Short: "Template service CLI",
}

var swaggerCmd = &cobra.Command{
	Use:   "swagger",
	Short: "Swagger tooling",
}

var swaggerGenerateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate Swagger documentation",
	Run: func(cmd *cobra.Command, args []string) {
		tooling.MustGenerateSwagger()
	},
}

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Database migrations",
}

var migrateUpCmd = &cobra.Command{
	Use:   "up",
	Short: "Apply all migrations",
	Run: func(cmd *cobra.Command, args []string) {
		migrations.MustMigrateUp()
	},
}

var migrateDownCmd = &cobra.Command{
	Use:   "down",
	Short: "Rollback last migration",
	Run: func(cmd *cobra.Command, args []string) {
		migrations.MustMigrateDown()
	},
}

var migrateDownToCmd = &cobra.Command{
	Use:   "down-to [version]",
	Args:  cobra.ExactArgs(1),
	Short: "Rollback migrations to version",
	Run: func(cmd *cobra.Command, args []string) {
		migrations.MustMigrateDownTo(args[0])
	},
}

var migrateStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show migration status",
	Run: func(cmd *cobra.Command, args []string) {
		migrations.MustMigrateStatus()
	},
}

var migrateVersionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show schema version",
	Run: func(cmd *cobra.Command, args []string) {
		migrations.MustMigrateVersion()
	},
}

var migrateCreateCmd = &cobra.Command{
	Use:   "create [name]",
	Args:  cobra.ExactArgs(1),
	Short: "Create 2-new migration",
	Run: func(cmd *cobra.Command, args []string) {
		typ, _ := cmd.Flags().GetString("type")
		migrations.MustMigrateCreate(args[0], typ)
	},
}

func init() {
	// Register the Swagger commands (documentation generation)
	swaggerCmd.AddCommand(swaggerGenerateCmd)
	rootCmd.AddCommand(swaggerCmd)

	// Add a flag to the migration creation command
	// Lets you choose the migration type: sql or go
	migrateCreateCmd.Flags().String("type", "sql", "Migration type (sql or go)")

	// Register the subcommands for managing database migrations
	migrateCmd.AddCommand(
		migrateUpCmd,      // apply all available migrations
		migrateDownCmd,    // roll back the last migration
		migrateDownToCmd,  // roll back migrations down to a given version
		migrateStatusCmd,  // print the current migration status
		migrateVersionCmd, // print the current database schema version
		migrateCreateCmd,  // create a new migration file
	)

	// Attach the migration command group to the root CLI command
	rootCmd.AddCommand(migrateCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		log.Println(err)
		os.Exit(1)
	}
}
