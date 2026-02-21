package http

// Example usage of HTTP handlers
// This file demonstrates how to integrate the handlers into your main application

/*
package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	
	"siakad-backend/internal/delivery/http"
	"siakad-backend/internal/repository"
	"siakad-backend/internal/usecase"
	"siakad-backend/internal/infrastructure/database"
)

func main() {
	// Initialize database
	db, err := database.NewDatabase()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	studentRepo := repository.NewStudentRepository(db)
	teacherRepo := repository.NewTeacherRepository(db)
	classRepo := repository.NewClassRepository(db)
	subjectRepo := repository.NewSubjectRepository(db)

	// Initialize usecases
	userUsecase := usecase.NewUserUsecase(userRepo)
	studentUsecase := usecase.NewStudentUsecase(studentRepo)
	teacherUsecase := usecase.NewTeacherUsecase(teacherRepo)
	classUsecase := usecase.NewClassUsecase(classRepo)
	subjectUsecase := usecase.NewSubjectUsecase(subjectRepo)

	// Initialize handlers
	handlers := http.NewHandlers(
		userUsecase,
		studentUsecase,
		teacherUsecase,
		classUsecase,
		subjectUsecase,
	)

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"success": false,
				"message": err.Error(),
			})
		},
	})

	// Middleware
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} - ${method} ${path}\n",
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))

	// Setup routes
	http.SetupRoutes(app, handlers)

	// Health check endpoint
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
			"message": "SIAKAD API is running",
		})
	})

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("Server starting on port %s", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
*/
