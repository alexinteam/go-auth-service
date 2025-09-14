package cmd

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"

	"user-profile-service/internal/config"
	"user-profile-service/internal/database"
	"user-profile-service/internal/handlers"
	"user-profile-service/internal/middleware"
	"user-profile-service/internal/repository"
	"user-profile-service/internal/services"
)

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Запуск сервера API",
	Long:  `Запускает HTTP сервер для API управления пользователями и профилями.`,
	Run: func(cmd *cobra.Command, args []string) {
		startServer()
	},
}

func init() {
	rootCmd.AddCommand(serverCmd)
}

func startServer() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	db, err := database.NewConnection(cfg.Database)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	redisClient, err := database.NewRedisConnection(cfg.Redis)
	if err != nil {
		log.Fatal("Failed to connect to Redis:", err)
	}

	userRepo := repository.NewUserRepository(db)
	profileRepo := repository.NewProfileRepository(db)

	authService := services.NewAuthService(userRepo, redisClient, cfg.JWT)
	profileService := services.NewProfileService(profileRepo, authService)

	authHandler := handlers.NewAuthHandler(authService)
	profileHandler := handlers.NewProfileHandler(profileService)

	r := gin.Default()

	// Middleware
	r.Use(middleware.CORS())
	r.Use(middleware.Logger())

	api := r.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.Refresh)
			auth.POST("/logout", middleware.AuthRequired(authService), authHandler.Logout)
		}

		profile := api.Group("/profile")
		profile.Use(middleware.AuthRequired(authService))
		{
			profile.GET("", profileHandler.GetProfile)
			profile.PUT("", profileHandler.UpdateProfile)
		}
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	log.Printf("Server starting on port %d", cfg.Server.Port)
	log.Fatal(r.Run(fmt.Sprintf(":%d", cfg.Server.Port)))
}
