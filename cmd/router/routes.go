package routes

import (
	"graded-challenge-p2w3/internal/handler"

	"github.com/labstack/echo/v4"
)

func SetupAuthRoutes(api *echo.Group, handler *handler.AuthHandler) {
	auth := api.Group("/auth")
	auth.POST("/register", handler.Register)
	auth.POST("/login", handler.Login)
}

func SetupUserRoutes(api *echo.Group, handler *handler.UserHandler, auth echo.MiddlewareFunc) {
	users := api.Group("/users")
	users.Use(auth)
	users.GET("/:id", handler.GetUserById)
	users.GET("/bmi", handler.GetBMI)
}

func SetupWorkoutRoutes(api *echo.Group, handler *handler.WorkoutHandler, auth echo.MiddlewareFunc) {
	workouts := api.Group("/workouts")
	workouts.Use(auth)

	workouts.GET("", handler.FindAllWorkoutByUser)
	workouts.GET("/:id", handler.FindById)
	workouts.POST("", handler.CreateWorkout)
	workouts.PUT("/:id", handler.UpdateWorkout)
	workouts.DELETE("/:id", handler.DeleteWorkout)
}

func SetupExerciseRoutes(api *echo.Group, handler *handler.ExerciseHandler, auth echo.MiddlewareFunc) {
	exercises := api.Group("/exercises")
	exercises.Use(auth)

	exercises.POST("", handler.CreateExercise)
	exercises.DELETE("/:id", handler.DeleteExercise)
}

func SetupExerciseLogsRoutes(api *echo.Group, handler *handler.ExerciseLogsHandler, auth echo.MiddlewareFunc) {
	exerciseLogs := api.Group("/logs")
	exerciseLogs.Use(auth)

	exerciseLogs.GET("", handler.FindAllExerciseLogsByUser)
	exerciseLogs.POST("", handler.CreateExerciseLogs)
}
