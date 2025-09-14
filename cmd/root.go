package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "user-profile-service",
	Short: "Сервис управления пользователями и профилями",
	Long:  `Сервис для аутентификации пользователей и управления их профилями.`,
}

func Execute() error {
	return rootCmd.Execute()
}
