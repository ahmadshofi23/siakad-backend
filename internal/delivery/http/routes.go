package http

import (
	"github.com/gofiber/fiber/v2"
	"siakad-backend/internal/domain"
	"siakad-backend/internal/middleware"
)

type Handlers struct {
	UserHandler              *UserHandler
	StudentHandler           *StudentHandler
	TeacherHandler           *TeacherHandler
	ClassHandler             *ClassHandler
	SubjectHandler           *SubjectHandler
	// Phase 2 handlers
	ScheduleHandler          *ScheduleHandler
	StudentAttendanceHandler *StudentAttendanceHandler
	TeacherAttendanceHandler *TeacherAttendanceHandler
	LeaveRequestHandler      *LeaveRequestHandler
	// Phase 3 handlers
	GradeComponentHandler         *GradeComponentHandler
	StudentGradeHandler           *StudentGradeHandler
	FinalGradeHandler             *FinalGradeHandler
	AttitudeGradeHandler          *AttitudeGradeHandler
	ReportCardHandler             *ReportCardHandler
	ExtracurricularHandler        *ExtracurricularHandler
	StudentExtracurricularHandler *StudentExtracurricularHandler
}

func NewHandlers(
	userUsecase domain.UserUsecase,
	studentUsecase domain.StudentUsecase,
	teacherUsecase domain.TeacherUsecase,
	classUsecase domain.ClassUsecase,
	subjectUsecase domain.SubjectUsecase,
	// Phase 2 usecases
	scheduleUsecase domain.ScheduleUsecase,
	studentAttendanceUsecase domain.StudentAttendanceUsecase,
	teacherAttendanceUsecase domain.TeacherAttendanceUsecase,
	leaveRequestUsecase domain.LeaveRequestUsecase,
	// Phase 3 usecases
	gradeComponentUsecase domain.GradeComponentUsecase,
	studentGradeUsecase domain.StudentGradeUsecase,
	finalGradeUsecase domain.FinalGradeUsecase,
	attitudeGradeUsecase domain.AttitudeGradeUsecase,
	reportCardUsecase domain.ReportCardUsecase,
	extracurricularUsecase domain.ExtracurricularUsecase,
	studentExtracurricularUsecase domain.StudentExtracurricularUsecase,
) *Handlers {
	return &Handlers{
		UserHandler:              NewUserHandler(userUsecase),
		StudentHandler:           NewStudentHandler(studentUsecase),
		TeacherHandler:           NewTeacherHandler(teacherUsecase),
		ClassHandler:             NewClassHandler(classUsecase),
		SubjectHandler:           NewSubjectHandler(subjectUsecase),
		// Phase 2 handlers
		ScheduleHandler:          NewScheduleHandler(scheduleUsecase),
		StudentAttendanceHandler: NewStudentAttendanceHandler(studentAttendanceUsecase),
		TeacherAttendanceHandler: NewTeacherAttendanceHandler(teacherAttendanceUsecase),
		LeaveRequestHandler:      NewLeaveRequestHandler(leaveRequestUsecase),
		// Phase 3 handlers
		GradeComponentHandler:         NewGradeComponentHandler(gradeComponentUsecase),
		StudentGradeHandler:           NewStudentGradeHandler(studentGradeUsecase),
		FinalGradeHandler:             NewFinalGradeHandler(finalGradeUsecase),
		AttitudeGradeHandler:          NewAttitudeGradeHandler(attitudeGradeUsecase),
		ReportCardHandler:             NewReportCardHandler(reportCardUsecase),
		ExtracurricularHandler:        NewExtracurricularHandler(extracurricularUsecase),
		StudentExtracurricularHandler: NewStudentExtracurricularHandler(studentExtracurricularUsecase),
	}
}

func SetupRoutes(app *fiber.App, handlers *Handlers) {
	api := app.Group("/api/v1")

	// Public routes
	auth := api.Group("/auth")
	auth.Post("/register", handlers.UserHandler.Register)
	auth.Post("/login", handlers.UserHandler.Login)

	// Protected routes (require authentication)
	// User routes
	users := api.Group("/users", middleware.AuthMiddleware())
	users.Get("/", handlers.UserHandler.GetAll)
	users.Get("/profile", handlers.UserHandler.GetProfile)
	users.Put("/profile", handlers.UserHandler.UpdateProfile)
	users.Put("/change-password", handlers.UserHandler.ChangePassword)
	users.Get("/:id", handlers.UserHandler.GetProfile)
	users.Put("/:id", handlers.UserHandler.UpdateProfile)
	users.Put("/:id/password", handlers.UserHandler.ChangePassword)
	users.Delete("/:id", middleware.RoleMiddleware("admin"), handlers.UserHandler.Delete)

	// Student routes
	students := api.Group("/students", middleware.AuthMiddleware())
	students.Post("/", handlers.StudentHandler.Create)
	students.Get("/", handlers.StudentHandler.GetAll)
	students.Get("/:id", handlers.StudentHandler.GetByID)
	students.Put("/:id", handlers.StudentHandler.Update)
	students.Delete("/:id", middleware.RoleMiddleware("admin", "kepala_sekolah"), handlers.StudentHandler.Delete)

	// Teacher routes
	teachers := api.Group("/teachers", middleware.AuthMiddleware())
	teachers.Post("/", handlers.TeacherHandler.Create)
	teachers.Get("/", handlers.TeacherHandler.GetAll)
	teachers.Get("/:id", handlers.TeacherHandler.GetByID)
	teachers.Put("/:id", handlers.TeacherHandler.Update)
	teachers.Delete("/:id", middleware.RoleMiddleware("admin", "kepala_sekolah"), handlers.TeacherHandler.Delete)

	// Class routes
	classes := api.Group("/classes", middleware.AuthMiddleware())
	classes.Post("/", handlers.ClassHandler.Create)
	classes.Get("/", handlers.ClassHandler.GetAll)
	classes.Get("/:id", handlers.ClassHandler.GetByID)
	classes.Put("/:id", handlers.ClassHandler.Update)
	classes.Delete("/:id", middleware.RoleMiddleware("admin", "kepala_sekolah"), handlers.ClassHandler.Delete)

	// Subject routes
	subjects := api.Group("/subjects", middleware.AuthMiddleware())
	subjects.Post("/", handlers.SubjectHandler.Create)
	subjects.Get("/", handlers.SubjectHandler.GetAll)
	subjects.Get("/:id", handlers.SubjectHandler.GetByID)
	subjects.Put("/:id", handlers.SubjectHandler.Update)
	subjects.Delete("/:id", middleware.RoleMiddleware("admin", "kepala_sekolah"), handlers.SubjectHandler.Delete)

	// Schedule routes (Phase 2)
	schedules := api.Group("/schedules", middleware.AuthMiddleware())
	schedules.Post("/", handlers.ScheduleHandler.Create)
	schedules.Get("/", handlers.ScheduleHandler.GetAll)
	schedules.Get("/class/:classId", handlers.ScheduleHandler.GetByClass)
	schedules.Get("/teacher/:teacherId", handlers.ScheduleHandler.GetByTeacher)
	schedules.Get("/:id", handlers.ScheduleHandler.GetByID)
	schedules.Put("/:id", handlers.ScheduleHandler.Update)
	schedules.Delete("/:id", middleware.RoleMiddleware("admin", "kepala_sekolah"), handlers.ScheduleHandler.Delete)

	// Student Attendance routes (Phase 2)
	studentAttendances := api.Group("/student-attendances", middleware.AuthMiddleware())
	studentAttendances.Post("/", handlers.StudentAttendanceHandler.Create)
	studentAttendances.Post("/bulk", handlers.StudentAttendanceHandler.BulkCreate)
	studentAttendances.Get("/", handlers.StudentAttendanceHandler.GetAll)
	studentAttendances.Get("/class/:classId", handlers.StudentAttendanceHandler.GetByClass)
	studentAttendances.Get("/recap/:studentId", handlers.StudentAttendanceHandler.GetByStudent)
	studentAttendances.Get("/class/:classId/recap", handlers.StudentAttendanceHandler.GetClassRecap)
	studentAttendances.Get("/:id", handlers.StudentAttendanceHandler.GetByID)
	studentAttendances.Put("/:id", handlers.StudentAttendanceHandler.Update)
	studentAttendances.Delete("/:id", middleware.RoleMiddleware("admin", "guru"), handlers.StudentAttendanceHandler.Delete)

	// Teacher Attendance routes (Phase 2)
	teacherAttendances := api.Group("/teacher-attendances", middleware.AuthMiddleware())
	teacherAttendances.Post("/", handlers.TeacherAttendanceHandler.Create)
	teacherAttendances.Get("/", handlers.TeacherAttendanceHandler.GetAll)
	teacherAttendances.Get("/today", handlers.TeacherAttendanceHandler.GetByDate)
	teacherAttendances.Get("/:id", handlers.TeacherAttendanceHandler.GetByID)
	teacherAttendances.Put("/:id/checkout", handlers.TeacherAttendanceHandler.CheckOut)
	teacherAttendances.Put("/:id", handlers.TeacherAttendanceHandler.Update)
	teacherAttendances.Delete("/:id", middleware.RoleMiddleware("admin"), handlers.TeacherAttendanceHandler.Delete)

	// Leave Request routes (Phase 2)
	leaveRequests := api.Group("/leave-requests", middleware.AuthMiddleware())
	leaveRequests.Post("/", handlers.LeaveRequestHandler.Create)
	leaveRequests.Get("/", handlers.LeaveRequestHandler.GetAll)
	leaveRequests.Get("/:id", handlers.LeaveRequestHandler.GetByID)
	leaveRequests.Put("/:id/approve", middleware.RoleMiddleware("admin", "kepala_sekolah"), handlers.LeaveRequestHandler.Approve)
	leaveRequests.Put("/:id/reject", middleware.RoleMiddleware("admin", "kepala_sekolah"), handlers.LeaveRequestHandler.Reject)
	leaveRequests.Put("/:id", handlers.LeaveRequestHandler.Update)
	leaveRequests.Delete("/:id", handlers.LeaveRequestHandler.Delete)

	// Grade Component routes (Phase 3)
	gradeComponents := api.Group("/grade-components", middleware.AuthMiddleware())
	gradeComponents.Post("/", middleware.RoleMiddleware("admin", "kepala_sekolah"), handlers.GradeComponentHandler.Create)
	gradeComponents.Get("/", handlers.GradeComponentHandler.GetAll)
	gradeComponents.Get("/:id", handlers.GradeComponentHandler.GetByID)
	gradeComponents.Put("/:id", middleware.RoleMiddleware("admin", "kepala_sekolah"), handlers.GradeComponentHandler.Update)
	gradeComponents.Delete("/:id", middleware.RoleMiddleware("admin"), handlers.GradeComponentHandler.Delete)

	// Student Grade routes (Phase 3)
	studentGrades := api.Group("/student-grades", middleware.AuthMiddleware())
	studentGrades.Post("/", middleware.RoleMiddleware("guru", "admin"), handlers.StudentGradeHandler.Create)
	studentGrades.Post("/bulk", middleware.RoleMiddleware("guru", "admin"), handlers.StudentGradeHandler.BulkCreate)
	studentGrades.Get("/", handlers.StudentGradeHandler.GetAll)
	studentGrades.Get("/student/:studentId", handlers.StudentGradeHandler.GetByStudent)
	studentGrades.Get("/:id", handlers.StudentGradeHandler.GetByID)
	studentGrades.Put("/:id", middleware.RoleMiddleware("guru", "admin"), handlers.StudentGradeHandler.Update)
	studentGrades.Delete("/:id", middleware.RoleMiddleware("admin"), handlers.StudentGradeHandler.Delete)

	// Final Grade routes (Phase 3)
	finalGrades := api.Group("/final-grades", middleware.AuthMiddleware())
	finalGrades.Post("/calculate/student/:studentId", middleware.RoleMiddleware("guru", "admin"), handlers.FinalGradeHandler.Calculate)
	finalGrades.Post("/calculate/class/:classId", middleware.RoleMiddleware("admin", "kepala_sekolah"), handlers.FinalGradeHandler.CalculateByClass)
	finalGrades.Get("/", handlers.FinalGradeHandler.GetAll)
	finalGrades.Get("/student/:studentId", handlers.FinalGradeHandler.GetByStudent)
	finalGrades.Get("/:id", handlers.FinalGradeHandler.GetByID)
	finalGrades.Put("/:id", middleware.RoleMiddleware("guru", "admin"), handlers.FinalGradeHandler.Update)
	finalGrades.Delete("/:id", middleware.RoleMiddleware("admin"), handlers.FinalGradeHandler.Delete)

	// Attitude Grade routes (Phase 3)
	attitudeGrades := api.Group("/attitude-grades", middleware.AuthMiddleware())
	attitudeGrades.Post("/", middleware.RoleMiddleware("guru", "admin"), handlers.AttitudeGradeHandler.Create)
	attitudeGrades.Get("/", handlers.AttitudeGradeHandler.GetAll)
	attitudeGrades.Get("/student/:studentId", handlers.AttitudeGradeHandler.GetByStudent)
	attitudeGrades.Get("/:id", handlers.AttitudeGradeHandler.GetByID)
	attitudeGrades.Put("/:id", middleware.RoleMiddleware("guru", "admin"), handlers.AttitudeGradeHandler.Update)
	attitudeGrades.Delete("/:id", middleware.RoleMiddleware("admin"), handlers.AttitudeGradeHandler.Delete)

	// Report Card routes (Phase 3)
	reportCards := api.Group("/report-cards", middleware.AuthMiddleware())
	reportCards.Post("/generate/student/:studentId", middleware.RoleMiddleware("admin", "guru"), handlers.ReportCardHandler.Generate)
	reportCards.Post("/generate/class/:classId", middleware.RoleMiddleware("admin", "kepala_sekolah"), handlers.ReportCardHandler.GenerateByClass)
	reportCards.Get("/", handlers.ReportCardHandler.GetAll)
	reportCards.Get("/student/:studentId", handlers.ReportCardHandler.GetByStudent)
	reportCards.Get("/:id", handlers.ReportCardHandler.GetByID)
	reportCards.Get("/:id/pdf", handlers.ReportCardHandler.DownloadPDF) // PDF download endpoint
	reportCards.Put("/:id", middleware.RoleMiddleware("guru", "admin"), handlers.ReportCardHandler.Update)
	reportCards.Put("/:id/publish", middleware.RoleMiddleware("admin", "kepala_sekolah"), handlers.ReportCardHandler.Publish)
	reportCards.Delete("/:id", middleware.RoleMiddleware("admin"), handlers.ReportCardHandler.Delete)

	// Extracurricular routes (Phase 3)
	extracurriculars := api.Group("/extracurriculars", middleware.AuthMiddleware())
	extracurriculars.Post("/", middleware.RoleMiddleware("admin"), handlers.ExtracurricularHandler.Create)
	extracurriculars.Get("/", handlers.ExtracurricularHandler.GetAll)
	extracurriculars.Get("/:id", handlers.ExtracurricularHandler.GetByID)
	extracurriculars.Put("/:id", middleware.RoleMiddleware("admin"), handlers.ExtracurricularHandler.Update)
	extracurriculars.Delete("/:id", middleware.RoleMiddleware("admin"), handlers.ExtracurricularHandler.Delete)

	// Student Extracurricular routes (Phase 3)
	studentExtracurriculars := api.Group("/student-extracurriculars", middleware.AuthMiddleware())
	studentExtracurriculars.Post("/", middleware.RoleMiddleware("guru", "admin"), handlers.StudentExtracurricularHandler.Assign)
	studentExtracurriculars.Get("/", handlers.StudentExtracurricularHandler.GetAll)
	studentExtracurriculars.Get("/student/:studentId", handlers.StudentExtracurricularHandler.GetByStudent)
	studentExtracurriculars.Get("/:id", handlers.StudentExtracurricularHandler.GetByID)
	studentExtracurriculars.Put("/:id", middleware.RoleMiddleware("guru", "admin"), handlers.StudentExtracurricularHandler.Update)
	studentExtracurriculars.Delete("/:id", middleware.RoleMiddleware("admin"), handlers.StudentExtracurricularHandler.Delete)

}
