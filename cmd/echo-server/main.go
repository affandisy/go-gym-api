package main

import (
	"context"
	"fmt"
	routes "graded-challenge-p2w3/cmd/router"
	_ "graded-challenge-p2w3/docs"
	"graded-challenge-p2w3/internal/handler"
	"graded-challenge-p2w3/internal/middleware"
	"graded-challenge-p2w3/internal/repository"
	"graded-challenge-p2w3/internal/service"
	"graded-challenge-p2w3/pkg/config"
	"graded-challenge-p2w3/pkg/database"
	"graded-challenge-p2w3/pkg/logger"
	"graded-challenge-p2w3/pkg/validator"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	echomiddleware "github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
)

//	@title			Gym API
//	@version		1.0
//	@description	This is a Gym API with Echo framework
//	@termsOfService	http://swagger.io/terms/

//	@contact.name	API Support
//	@contact.url	http://www.swagger.io/support
//	@contact.email	support@swagger.io

//	@license.name	MIT
//	@license.url	https://opensource.org/licenses/MIT

//	@host		localhost:8080
//	@BasePath	/api/v1

// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
// @description				Type "Bearer" followed by a space and JWT token.
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	rapidAPIKEY := os.Getenv("RAPID_API_KEY")
	rapidAPIHOST := os.Getenv("RAPID_API_HOST")

	// Init logger
	logger.Init()
	logger.Info("Starting Gym API")

	// Init database
	db, err := database.InitPostgres(cfg)
	if err != nil {
		logger.Fatal("Failed to migrate database", "error", err)
	}

	// Init validator
	validate := validator.New()

	// Init repo
	authRepo := repository.NewUserRepository(db)
	userRepo := repository.NewUserRepository(db)
	workoutRepo := repository.NewWorkoutRepository(db)
	exerciseRepo := repository.NewExerciseRepository(db)
	exerciseLogsRepo := repository.NewExerciseLogsRepository(db)
	bmiRepo := repository.NewRapidAPIClient(rapidAPIKEY, rapidAPIHOST)

	// Init service
	authService := service.NewAuthService(authRepo, validate)
	userService := service.NewUserService(userRepo, bmiRepo)
	workoutService := service.NewWorkoutService(workoutRepo, userRepo)
	exerciseService := service.NewExerciseService(exerciseRepo, workoutRepo)
	exerciseLogsService := service.NewExerciseLogsService(exerciseLogsRepo, userRepo, exerciseRepo)

	// Init handler
	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)
	workoutHandler := handler.NewWorkoutHandler(workoutService)
	exerciseHandler := handler.NewExerciseHandler(exerciseService)
	exerciseLogsHandler := handler.NewExerciseLogsHandler(exerciseLogsService)

	// Init echo
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true

	// Built-in middleware
	e.Use(echomiddleware.Logger())
	e.Use(echomiddleware.Recover())
	e.Use(echomiddleware.CORS())

	// Swagger documentation
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	// Setup routes
	api := e.Group("/api/v1")
	routes.SetupAuthRoutes(api, authHandler)
	routes.SetupUserRoutes(api, userHandler, middleware.AuthMiddleware())
	routes.SetupWorkoutRoutes(api, workoutHandler, middleware.AuthMiddleware())
	routes.SetupExerciseRoutes(api, exerciseHandler, middleware.AuthMiddleware())
	routes.SetupExerciseLogsRoutes(api, exerciseLogsHandler, middleware.AuthMiddleware())

	// Goroutine server
	go func() {
		addr := fmt.Sprintf(":%s", cfg.Server.Port)
		logger.Info("Server strarting", "address", addr)
		if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", "error", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	// Logger info
	logger.Info("Shutting down server")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		logger.Error("Server shutdown error", "error", err)
	}

	logger.Info("Server stopped")
}
