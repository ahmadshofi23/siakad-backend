package main

import (
	"fmt"
	"log"
	"siakad-backend/internal/delivery/http"
	"siakad-backend/internal/infrastructure/config"
	"siakad-backend/internal/infrastructure/database"
	"siakad-backend/internal/middleware"
	"siakad-backend/internal/repository"
	"siakad-backend/internal/usecase"
	"siakad-backend/pkg/jwt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Set JWT secret
	jwt.SetSecret(cfg.JWT.Secret)

	// Connect to database
	db, err := database.NewMySQLDatabase(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	studentRepo := repository.NewStudentRepository(db)
	teacherRepo := repository.NewTeacherRepository(db)
	classRepo := repository.NewClassRepository(db)
	subjectRepo := repository.NewSubjectRepository(db)
	// Phase 2 repositories
	scheduleRepo := repository.NewScheduleRepository(db)
	studentAttendanceRepo := repository.NewStudentAttendanceRepository(db)
	teacherAttendanceRepo := repository.NewTeacherAttendanceRepository(db)
	leaveRequestRepo := repository.NewLeaveRequestRepository(db)
	// Phase 3 repositories
	gradeComponentRepo := repository.NewGradeComponentRepository(db)
	studentGradeRepo := repository.NewStudentGradeRepository(db)
	finalGradeRepo := repository.NewFinalGradeRepository(db)
	attitudeGradeRepo := repository.NewAttitudeGradeRepository(db)
	reportCardRepo := repository.NewReportCardRepository(db)
	extracurricularRepo := repository.NewExtracurricularRepository(db)
	studentExtracurricularRepo := repository.NewStudentExtracurricularRepository(db)

	// Initialize usecases
	userUsecase := usecase.NewUserUsecase(userRepo)
	studentUsecase := usecase.NewStudentUsecase(studentRepo, classRepo)
	teacherUsecase := usecase.NewTeacherUsecase(teacherRepo, userRepo)
	classUsecase := usecase.NewClassUsecase(classRepo, teacherRepo)
	subjectUsecase := usecase.NewSubjectUsecase(subjectRepo)
	// Phase 2 usecases
	scheduleUsecase := usecase.NewScheduleUsecase(scheduleRepo, classRepo, subjectRepo, teacherRepo)
	studentAttendanceUsecase := usecase.NewStudentAttendanceUsecase(studentAttendanceRepo, studentRepo, classRepo)
	teacherAttendanceUsecase := usecase.NewTeacherAttendanceUsecase(teacherAttendanceRepo, teacherRepo)
	leaveRequestUsecase := usecase.NewLeaveRequestUsecase(leaveRequestRepo, teacherRepo, userRepo)
	// Phase 3 usecases
	gradeComponentUsecase := usecase.NewGradeComponentUsecase(gradeComponentRepo)
	studentGradeUsecase := usecase.NewStudentGradeUsecase(studentGradeRepo)
	finalGradeUsecase := usecase.NewFinalGradeUsecase(finalGradeRepo, studentGradeRepo, gradeComponentRepo, studentRepo, subjectRepo)
	attitudeGradeUsecase := usecase.NewAttitudeGradeUsecase(attitudeGradeRepo)
	reportCardUsecase := usecase.NewReportCardUsecase(reportCardRepo, finalGradeRepo, attitudeGradeRepo, studentExtracurricularRepo, studentAttendanceRepo)
	extracurricularUsecase := usecase.NewExtracurricularUsecase(extracurricularRepo)
	studentExtracurricularUsecase := usecase.NewStudentExtracurricularUsecase(studentExtracurricularRepo)

	// Initialize handlers
	handlers := http.NewHandlers(
		userUsecase,
		studentUsecase,
		teacherUsecase,
		classUsecase,
		subjectUsecase,
		// Phase 2 handlers
		scheduleUsecase,
		studentAttendanceUsecase,
		teacherAttendanceUsecase,
		leaveRequestUsecase,
		// Phase 3 handlers
		gradeComponentUsecase,
		studentGradeUsecase,
		finalGradeUsecase,
		attitudeGradeUsecase,
		reportCardUsecase,
		extracurricularUsecase,
		studentExtracurricularUsecase,
	)

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		AppName:      cfg.App.Name,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	})

	// Global middleware
	app.Use(recover.New())
	app.Use(middleware.Logger())
	app.Use(middleware.CORS(cfg.CORS.AllowedOrigins))

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"message": "SIAKAD Backend is running",
		})
	})

	// Root route
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"success": true,
			"message": "SIAKAD API is running",
			"version": "1.0.0",
		})
	})

	// Setup routes
	http.SetupRoutes(app, handlers)

	// Start server
	port := fmt.Sprintf(":%s", cfg.App.Port)
	log.Printf("🚀 Server is running on http://localhost%s\n", port)
	if err := app.Listen(port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
