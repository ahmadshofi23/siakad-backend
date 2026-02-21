package http

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"siakad-backend/internal/domain"
	"siakad-backend/pkg/pdf"
	"siakad-backend/pkg/response"
)

type ReportCardHandler struct {
	usecase domain.ReportCardUsecase
}

func NewReportCardHandler(usecase domain.ReportCardUsecase) *ReportCardHandler {
	return &ReportCardHandler{usecase: usecase}
}

func (h *ReportCardHandler) Generate(c *fiber.Ctx) error {
	studentID, err := strconv.ParseUint(c.Params("studentId"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid student ID", err.Error()))
	}

	academicYear := c.Query("academic_year", "2024/2025")
	semester := c.Query("semester", "ganjil")

	if err := h.usecase.Generate(uint(studentID), academicYear, semester); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to generate report card", err.Error()))
	}

	return c.JSON(response.Success("Report card generated successfully", nil))
}

func (h *ReportCardHandler) GenerateByClass(c *fiber.Ctx) error {
	classID, err := strconv.ParseUint(c.Params("classId"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid class ID", err.Error()))
	}

	academicYear := c.Query("academic_year", "2024/2025")
	semester := c.Query("semester", "ganjil")

	if err := h.usecase.GenerateByClass(uint(classID), academicYear, semester); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to generate report cards", err.Error()))
	}

	return c.JSON(response.Success("Report cards generated successfully", nil))
}

func (h *ReportCardHandler) GetAll(c *fiber.Ctx) error {
	classID, _ := strconv.ParseUint(c.Query("class_id", "0"), 10, 32)
	academicYear := c.Query("academic_year", "")
	semester := c.Query("semester", "")

	cards, err := h.usecase.GetAll(uint(classID), academicYear, semester)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to get report cards", err.Error()))
	}

	return c.JSON(response.Success("Report cards retrieved successfully", cards))
}

func (h *ReportCardHandler) GetByStudent(c *fiber.Ctx) error {
	studentID, err := strconv.ParseUint(c.Params("studentId"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid student ID", err.Error()))
	}

	academicYear := c.Query("academic_year", "")
	semester := c.Query("semester", "")

	card, err := h.usecase.GetByStudent(uint(studentID), academicYear, semester)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(response.Error("Report card not found", err.Error()))
	}

	return c.JSON(response.Success("Report card retrieved successfully", card))
}

func (h *ReportCardHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid ID", err.Error()))
	}

	card, err := h.usecase.GetByID(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(response.Error("Report card not found", err.Error()))
	}

	return c.JSON(response.Success("Report card retrieved successfully", card))
}

func (h *ReportCardHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid ID", err.Error()))
	}

	var card domain.ReportCard
	if err := c.BodyParser(&card); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid request body", err.Error()))
	}

	if err := h.usecase.Update(uint(id), &card); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to update report card", err.Error()))
	}

	return c.JSON(response.Success("Report card updated successfully", card))
}

func (h *ReportCardHandler) Publish(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid ID", err.Error()))
	}

	if err := h.usecase.Publish(uint(id)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to publish report card", err.Error()))
	}

	return c.JSON(response.Success("Report card published successfully", nil))
}

func (h *ReportCardHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid ID", err.Error()))
	}

	if err := h.usecase.Delete(uint(id)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to delete report card", err.Error()))
	}

	return c.JSON(response.Success("Report card deleted successfully", nil))
}

func (h *ReportCardHandler) DownloadPDF(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid ID", err.Error()))
	}

	// Get report card detail
	detail, err := h.usecase.GetByID(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(response.Error("Report card not found", err.Error()))
	}

	// Generate PDF using enhanced generator
	generator := pdf.NewReportCardPDFGeneratorEnhanced()
	pdfBytes, err := generator.Generate(detail)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to generate PDF", err.Error()))
	}

	// Set response headers for PDF download
	filename := "Raport_"
	if detail.ReportCard.Student != nil {
		filename += detail.ReportCard.Student.NISN + "_"
	}
	filename += detail.ReportCard.AcademicYear + "_" + detail.ReportCard.Semester + ".pdf"

	c.Set("Content-Type", "application/pdf")
	c.Set("Content-Disposition", "attachment; filename="+filename)
	
	return c.Send(pdfBytes)
}
