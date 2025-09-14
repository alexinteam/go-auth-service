package cmd

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"user-profile-service/internal/config"
	"user-profile-service/internal/database"

	"github.com/spf13/cobra"
)

// migrateCmd represents the migrate command
var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Выполнение миграций базы данных",
	Long:  `Выполняет миграции базы данных для создания необходимых таблиц и индексов.`,
	Run: func(cmd *cobra.Command, args []string) {
		runMigrations()
	},
}

func init() {
	rootCmd.AddCommand(migrateCmd)
}

func runMigrations() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	// Initialize database connection
	db, err := database.NewConnection(cfg.Database)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Read migration file
	migrationPath := filepath.Join("internal", "database", "migrations.sql")
	migrationSQL, err := os.ReadFile(migrationPath)
	if err != nil {
		log.Fatal("Failed to read migration file:", err)
	}

	// Execute migration
	fmt.Println("Executing database migrations...")
	_, err = db.Exec(string(migrationSQL))
	if err != nil {
		log.Fatal("Failed to execute migrations:", err)
	}

	fmt.Println("Database migrations completed successfully!")
}
