package pdf

import (
	"fmt"
	"github.com/jung-kurt/gofpdf"
	"siakad-backend/internal/domain"
)

type ReportCardPDFGeneratorEnhanced struct {
	pdf *gofpdf.Fpdf
}

// bytesWriter implements io.Writer for []byte
type bytesWriterEnhanced struct {
	buf *[]byte
}

func (w *bytesWriterEnhanced) Write(p []byte) (n int, err error) {
	*w.buf = append(*w.buf, p...)
	return len(p), nil
}

func NewReportCardPDFGeneratorEnhanced() *ReportCardPDFGeneratorEnhanced {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(12, 12, 12)
	pdf.SetAutoPageBreak(true, 12)

	return &ReportCardPDFGeneratorEnhanced{
		pdf: pdf,
	}
}

func (g *ReportCardPDFGeneratorEnhanced) Generate(detail *domain.ReportCardDetail) ([]byte, error) {
	g.pdf.AddPage()

	// Enhanced Header with colors
	g.addEnhancedHeader(detail.ReportCard)

	// Student Info with better layout
	g.addEnhancedStudentInfo(detail.ReportCard)

	// Academic Grades Table with colors
	g.addEnhancedGradesTable(detail.FinalGrades, detail.ReportCard)

	// Attitude Grades with better styling
	g.addEnhancedAttitudeGrades(detail.AttitudeGrades)

	// Extracurriculars with better styling
	g.addEnhancedExtracurriculars(detail.Extracurriculars)

	// Notes Section
	g.addEnhancedNotes(detail.ReportCard)

	// Signatures with better layout
	g.addEnhancedSignatures()

	// Output PDF to bytes
	var buf []byte
	writer := &bytesWriterEnhanced{buf: &buf}
	err := g.pdf.Output(writer)
	if err != nil {
		return nil, err
	}

	return buf, nil
}

func (g *ReportCardPDFGeneratorEnhanced) addEnhancedHeader(card *domain.ReportCard) {
	// Colorful header background with gradient effect (using layered rectangles)
	g.pdf.SetFillColor(41, 128, 185) // Blue color
	g.pdf.Rect(10, 8, 190, 40, "F")
	
	// Lighter blue for gradient effect
	g.pdf.SetAlpha(0.3, "Normal")
	g.pdf.SetFillColor(52, 152, 219)
	g.pdf.Rect(10, 8, 190, 10, "F")
	g.pdf.SetAlpha(1.0, "Normal")

	// School name (white text on blue background)
	g.pdf.SetTextColor(255, 255, 255)
	g.pdf.SetFont("Arial", "B", 20)
	g.pdf.SetXY(10, 14)
	g.pdf.CellFormat(190, 10, "SD NEGERI 01 JAKARTA", "0", 1, "C", false, 0, "")

	// Subtitle
	g.pdf.SetFont("Arial", "I", 10)
	g.pdf.SetXY(10, 24)
	g.pdf.CellFormat(190, 6, "Jl. Pendidikan No. 123, Jakarta Pusat", "0", 1, "C", false, 0, "")

	// Report card title
	g.pdf.SetFont("Arial", "B", 16)
	g.pdf.SetXY(10, 32)
	g.pdf.CellFormat(190, 8, "LAPORAN HASIL BELAJAR SISWA (RAPORT)", "0", 1, "C", false, 0, "")

	// Academic year and semester in box
	semester := "Ganjil (1)"
	if card.Semester == "genap" {
		semester = "Genap (2)"
	}
	g.pdf.SetFont("Arial", "B", 11)
	g.pdf.SetXY(10, 41)
	g.pdf.SetFillColor(236, 240, 241) // Light gray
	g.pdf.SetTextColor(52, 73, 94)    // Dark gray
	g.pdf.CellFormat(190, 7, fmt.Sprintf("Tahun Pelajaran %s - Semester %s", card.AcademicYear, semester), "0", 1, "C", true, 0, "")

	// Reset text color to black
	g.pdf.SetTextColor(0, 0, 0)
	g.pdf.Ln(3)

	// Decorative line
	g.pdf.SetDrawColor(41, 128, 185)
	g.pdf.SetLineWidth(0.5)
	g.pdf.Line(12, g.pdf.GetY(), 198, g.pdf.GetY())
	g.pdf.SetDrawColor(0, 0, 0)
	g.pdf.SetLineWidth(0.2)
	g.pdf.Ln(4)
}

func (g *ReportCardPDFGeneratorEnhanced) addEnhancedStudentInfo(card *domain.ReportCard) {
	// Section title with background
	g.pdf.SetFillColor(52, 152, 219) // Blue
	g.pdf.SetTextColor(255, 255, 255)
	g.pdf.SetFont("Arial", "B", 11)
	g.pdf.CellFormat(0, 7, "DATA SISWA", "0", 1, "L", true, 0, "")
	g.pdf.SetTextColor(0, 0, 0)
	g.pdf.Ln(2)

	// Student info in two columns
	g.pdf.SetFont("Arial", "", 10)
	leftX := 15.0
	rightX := 105.0
	lineHeight := 6.0

	// Left column
	g.pdf.SetXY(leftX, g.pdf.GetY())
	g.pdf.Cell(40, lineHeight, "Nama Siswa")
	g.pdf.Cell(3, lineHeight, ":")
	g.pdf.SetFont("Arial", "B", 10)
	g.pdf.Cell(0, lineHeight, card.Student.FullName)
	g.pdf.Ln(lineHeight)

	g.pdf.SetFont("Arial", "", 10)
	g.pdf.SetX(leftX)
	g.pdf.Cell(40, lineHeight, "NISN")
	g.pdf.Cell(3, lineHeight, ":")
	g.pdf.Cell(0, lineHeight, card.Student.NISN)
	g.pdf.Ln(lineHeight)

	// Right column (move up)
	currentY := g.pdf.GetY() - (lineHeight * 2)
	g.pdf.SetXY(rightX, currentY)
	g.pdf.Cell(35, lineHeight, "Kelas")
	g.pdf.Cell(3, lineHeight, ":")
	g.pdf.SetFont("Arial", "B", 10)
	g.pdf.Cell(0, lineHeight, card.Class.Name)

	g.pdf.SetXY(rightX, currentY+lineHeight)
	g.pdf.SetFont("Arial", "", 10)
	g.pdf.Cell(35, lineHeight, "Wali Kelas")
	g.pdf.Cell(3, lineHeight, ":")
	if card.Class.HomeroomTeacher != nil {
		g.pdf.Cell(0, lineHeight, card.Class.HomeroomTeacher.FullName)
	} else {
		g.pdf.Cell(0, lineHeight, "-")
	}

	g.pdf.Ln(lineHeight + 3)

	// Decorative line
	g.pdf.SetDrawColor(189, 195, 199)
	g.pdf.Line(12, g.pdf.GetY(), 198, g.pdf.GetY())
	g.pdf.SetDrawColor(0, 0, 0)
	g.pdf.Ln(4)
}

func (g *ReportCardPDFGeneratorEnhanced) addEnhancedGradesTable(grades []domain.FinalGrade, card *domain.ReportCard) {
	// Section title with background
	g.pdf.SetFillColor(52, 152, 219)
	g.pdf.SetTextColor(255, 255, 255)
	g.pdf.SetFont("Arial", "B", 11)
	g.pdf.CellFormat(0, 7, "CAPAIAN HASIL BELAJAR", "0", 1, "L", true, 0, "")
	g.pdf.SetTextColor(0, 0, 0)
	g.pdf.Ln(2)

	// Table header with colors
	g.pdf.SetFillColor(41, 128, 185) // Blue
	g.pdf.SetTextColor(255, 255, 255)
	g.pdf.SetFont("Arial", "B", 9)

	g.pdf.CellFormat(10, 7, "No", "1", 0, "C", true, 0, "")
	g.pdf.CellFormat(85, 7, "Mata Pelajaran", "1", 0, "C", true, 0, "")
	g.pdf.CellFormat(25, 7, "KKM", "1", 0, "C", true, 0, "")
	g.pdf.CellFormat(25, 7, "Nilai", "1", 0, "C", true, 0, "")
	g.pdf.CellFormat(20, 7, "Huruf", "1", 0, "C", true, 0, "")
	g.pdf.CellFormat(21, 7, "Predikat", "1", 1, "C", true, 0, "")

	// Table rows with alternating colors
	g.pdf.SetFont("Arial", "", 9)
	g.pdf.SetTextColor(0, 0, 0)

	if len(grades) == 0 {
		g.pdf.SetFillColor(255, 255, 255)
		g.pdf.CellFormat(186, 7, "Belum ada data nilai", "1", 1, "C", true, 0, "")
	} else {
		for i, grade := range grades {
			// Alternating row colors
			if i%2 == 0 {
				g.pdf.SetFillColor(245, 247, 250) // Light blue-gray
			} else {
				g.pdf.SetFillColor(255, 255, 255) // White
			}

			g.pdf.CellFormat(10, 7, fmt.Sprintf("%d", i+1), "1", 0, "C", true, 0, "")
			g.pdf.CellFormat(85, 7, grade.Subject.Name, "1", 0, "L", true, 0, "")
			g.pdf.CellFormat(25, 7, fmt.Sprintf("%.0f", grade.KKM), "1", 0, "C", true, 0, "")
			g.pdf.CellFormat(25, 7, fmt.Sprintf("%.1f", grade.FinalScore), "1", 0, "C", true, 0, "")

			// Color-coded letter grade
			g.pdf.SetFont("Arial", "B", 9)
			gradeColor := g.getGradeColor(grade.LetterGrade)
			g.pdf.SetFillColor(gradeColor[0], gradeColor[1], gradeColor[2])
			g.pdf.SetTextColor(255, 255, 255)
			g.pdf.CellFormat(20, 7, grade.LetterGrade, "1", 0, "C", true, 0, "")

			g.pdf.SetFont("Arial", "", 9)
			g.pdf.SetTextColor(0, 0, 0)
			if i%2 == 0 {
				g.pdf.SetFillColor(245, 247, 250)
			} else {
				g.pdf.SetFillColor(255, 255, 255)
			}

			predicateText := g.formatPredicate(grade.Predicate)
			g.pdf.CellFormat(21, 7, predicateText, "1", 1, "C", true, 0, "")
		}
	}

	// Average score row
	g.pdf.SetFillColor(52, 152, 219)
	g.pdf.SetTextColor(255, 255, 255)
	g.pdf.SetFont("Arial", "B", 9)
	g.pdf.CellFormat(120, 7, "RATA-RATA", "1", 0, "C", true, 0, "")
	avgScore := 0.0
	if card.AverageScore != nil {
		avgScore = *card.AverageScore
	}
	g.pdf.CellFormat(25, 7, fmt.Sprintf("%.2f", avgScore), "1", 0, "C", true, 0, "")
	
	// Average letter grade
	avgGrade := g.scoreToLetterGrade(avgScore)
	gradeColor := g.getGradeColor(avgGrade)
	g.pdf.SetFillColor(gradeColor[0], gradeColor[1], gradeColor[2])
	g.pdf.CellFormat(20, 7, avgGrade, "1", 0, "C", true, 0, "")
	
	g.pdf.SetFillColor(52, 152, 219)
	avgPredicate := g.scoreToPredicate(avgScore)
	g.pdf.CellFormat(21, 7, g.formatPredicate(avgPredicate), "1", 1, "C", true, 0, "")

	g.pdf.SetTextColor(0, 0, 0)
	g.pdf.Ln(4)
}

func (g *ReportCardPDFGeneratorEnhanced) addEnhancedAttitudeGrades(grades []domain.AttitudeGrade) {
	// Section title
	g.pdf.SetFillColor(52, 152, 219)
	g.pdf.SetTextColor(255, 255, 255)
	g.pdf.SetFont("Arial", "B", 11)
	g.pdf.CellFormat(0, 7, "PENILAIAN SIKAP", "0", 1, "L", true, 0, "")
	g.pdf.SetTextColor(0, 0, 0)
	g.pdf.Ln(2)

	if len(grades) == 0 {
		g.pdf.SetFont("Arial", "I", 9)
		g.pdf.Cell(0, 6, "Belum ada data nilai sikap")
		g.pdf.Ln(10)
		return
	}

	g.pdf.SetFont("Arial", "", 9)
	for i, attitude := range grades {
		// Aspect type badge
		aspectLabel := "Spiritual"
		bgColor := []int{155, 89, 182} // Purple
		if attitude.AspectType == "social" {
			aspectLabel = "Sosial"
			bgColor = []int{26, 188, 156} // Green
		}

		g.pdf.SetFillColor(bgColor[0], bgColor[1], bgColor[2])
		g.pdf.SetTextColor(255, 255, 255)
		g.pdf.SetFont("Arial", "B", 9)
		g.pdf.CellFormat(30, 6, aspectLabel, "0", 0, "L", true, 0, "")

		g.pdf.SetTextColor(0, 0, 0)
		g.pdf.SetFont("Arial", "B", 9)
		g.pdf.CellFormat(5, 6, ":", "0", 0, "L", false, 0, "")
		g.pdf.SetFont("Arial", "", 9)
		g.pdf.CellFormat(130, 6, attitude.AspectName, "0", 0, "L", false, 0, "")

		// Grade badge
		gradeColor := g.getGradeColor(attitude.Grade)
		g.pdf.SetFillColor(gradeColor[0], gradeColor[1], gradeColor[2])
		g.pdf.SetTextColor(255, 255, 255)
		g.pdf.SetFont("Arial", "B", 10)
		g.pdf.CellFormat(21, 6, attitude.Grade, "0", 1, "C", true, 0, "")

		g.pdf.SetTextColor(0, 0, 0)
		g.pdf.SetFont("Arial", "I", 8)
		g.pdf.SetX(37)
		g.pdf.MultiCell(159, 5, attitude.Description, "0", "L", false)

		if i < len(grades)-1 {
			g.pdf.Ln(2)
		}
	}

	g.pdf.Ln(4)
}

func (g *ReportCardPDFGeneratorEnhanced) addEnhancedExtracurriculars(ekstrakurikuler []domain.StudentExtracurricular) {
	// Section title
	g.pdf.SetFillColor(52, 152, 219)
	g.pdf.SetTextColor(255, 255, 255)
	g.pdf.SetFont("Arial", "B", 11)
	g.pdf.CellFormat(0, 7, "KEGIATAN EKSTRAKURIKULER", "0", 1, "L", true, 0, "")
	g.pdf.SetTextColor(0, 0, 0)
	g.pdf.Ln(2)

	if len(ekstrakurikuler) == 0 {
		g.pdf.SetFont("Arial", "I", 9)
		g.pdf.Cell(0, 6, "Belum mengikuti kegiatan ekstrakurikuler")
		g.pdf.Ln(10)
		return
	}

	// Table header
	g.pdf.SetFillColor(41, 128, 185)
	g.pdf.SetTextColor(255, 255, 255)
	g.pdf.SetFont("Arial", "B", 9)

	g.pdf.CellFormat(10, 7, "No", "1", 0, "C", true, 0, "")
	g.pdf.CellFormat(80, 7, "Kegiatan", "1", 0, "C", true, 0, "")
	g.pdf.CellFormat(25, 7, "Nilai", "1", 0, "C", true, 0, "")
	g.pdf.CellFormat(71, 7, "Keterangan", "1", 1, "C", true, 0, "")

	// Table rows
	g.pdf.SetFont("Arial", "", 9)
	g.pdf.SetTextColor(0, 0, 0)

	for i, ekskul := range ekstrakurikuler {
		if i%2 == 0 {
			g.pdf.SetFillColor(245, 247, 250)
		} else {
			g.pdf.SetFillColor(255, 255, 255)
		}

		g.pdf.CellFormat(10, 7, fmt.Sprintf("%d", i+1), "1", 0, "C", true, 0, "")
		g.pdf.CellFormat(80, 7, ekskul.Extracurricular.Name, "1", 0, "L", true, 0, "")

		// Color-coded grade
		gradeColor := g.getGradeColor(ekskul.Grade)
		g.pdf.SetFillColor(gradeColor[0], gradeColor[1], gradeColor[2])
		g.pdf.SetTextColor(255, 255, 255)
		g.pdf.SetFont("Arial", "B", 9)
		g.pdf.CellFormat(25, 7, ekskul.Grade, "1", 0, "C", true, 0, "")

		g.pdf.SetFont("Arial", "", 9)
		g.pdf.SetTextColor(0, 0, 0)
		if i%2 == 0 {
			g.pdf.SetFillColor(245, 247, 250)
		} else {
			g.pdf.SetFillColor(255, 255, 255)
		}
		g.pdf.CellFormat(71, 7, ekskul.Description, "1", 1, "L", true, 0, "")
	}

	g.pdf.Ln(4)
}

func (g *ReportCardPDFGeneratorEnhanced) addEnhancedNotes(card *domain.ReportCard) {
	// Section title
	g.pdf.SetFillColor(52, 152, 219)
	g.pdf.SetTextColor(255, 255, 255)
	g.pdf.SetFont("Arial", "B", 11)
	g.pdf.CellFormat(0, 7, "CATATAN", "0", 1, "L", true, 0, "")
	g.pdf.SetTextColor(0, 0, 0)
	g.pdf.Ln(2)

	g.pdf.SetFont("Arial", "", 9)

	// Homeroom notes
	g.pdf.SetFont("Arial", "B", 9)
	g.pdf.Cell(0, 5, "Catatan Wali Kelas:")
	g.pdf.Ln(5)
	g.pdf.SetFont("Arial", "", 9)
	if card.HomeroomNotes != "" {
		g.pdf.MultiCell(0, 5, card.HomeroomNotes, "0", "L", false)
	} else {
		g.pdf.SetFont("Arial", "I", 9)
		g.pdf.Cell(0, 5, "-")
	}
	g.pdf.Ln(3)

	// Principal notes
	g.pdf.SetFont("Arial", "B", 9)
	g.pdf.Cell(0, 5, "Catatan Kepala Sekolah:")
	g.pdf.Ln(5)
	g.pdf.SetFont("Arial", "", 9)
	if card.PrincipalNotes != "" {
		g.pdf.MultiCell(0, 5, card.PrincipalNotes, "0", "L", false)
	} else {
		g.pdf.SetFont("Arial", "I", 9)
		g.pdf.Cell(0, 5, "-")
	}
	g.pdf.Ln(5)
}

func (g *ReportCardPDFGeneratorEnhanced) addEnhancedSignatures() {
	currentY := g.pdf.GetY()

	// Check if we need a new page for signatures
	if currentY > 240 {
		g.pdf.AddPage()
		currentY = 20
	}

	g.pdf.SetFont("Arial", "", 9)

	// Three columns: Parent, Homeroom, Principal
	colWidth := 62.0
	startX := 12.0

	// Parent signature
	g.pdf.SetXY(startX, currentY)
	g.pdf.Cell(colWidth, 5, "Orang Tua/Wali")
	g.pdf.Ln(20)
	g.pdf.SetX(startX)
	g.pdf.Cell(colWidth, 5, "_________________")
	g.pdf.Ln(5)

	// Homeroom teacher signature
	g.pdf.SetXY(startX+colWidth, currentY)
	g.pdf.Cell(colWidth, 5, "Wali Kelas")
	g.pdf.SetXY(startX+colWidth, currentY+20)
	g.pdf.Cell(colWidth, 5, "_________________")

	// Principal signature
	g.pdf.SetXY(startX+(colWidth*2), currentY)
	g.pdf.Cell(colWidth, 5, "Kepala Sekolah")
	g.pdf.SetXY(startX+(colWidth*2), currentY+20)
	g.pdf.Cell(colWidth, 5, "_________________")

	// Footer note
	g.pdf.SetY(currentY + 30)
	g.pdf.SetFont("Arial", "I", 8)
	g.pdf.SetTextColor(128, 128, 128)
	g.pdf.CellFormat(0, 5, "Dokumen ini dicetak secara otomatis oleh Sistem Informasi Akademik", "0", 1, "C", false, 0, "")
}

// Helper functions
func (g *ReportCardPDFGeneratorEnhanced) getGradeColor(grade string) []int {
	switch grade {
	case "A":
		return []int{46, 204, 113} // Green
	case "B":
		return []int{52, 152, 219} // Blue
	case "C":
		return []int{241, 196, 15} // Yellow
	case "D":
		return []int{230, 126, 34} // Orange
	case "E":
		return []int{231, 76, 60} // Red
	default:
		return []int{149, 165, 166} // Gray
	}
}

func (g *ReportCardPDFGeneratorEnhanced) formatPredicate(predicate string) string {
	switch predicate {
	case "sangat_baik":
		return "SB"
	case "baik":
		return "B"
	case "cukup":
		return "C"
	case "kurang":
		return "K"
	default:
		return "-"
	}
}

func (g *ReportCardPDFGeneratorEnhanced) scoreToLetterGrade(score float64) string {
	if score >= 90 {
		return "A"
	} else if score >= 80 {
		return "B"
	} else if score >= 70 {
		return "C"
	} else if score >= 60 {
		return "D"
	}
	return "E"
}

func (g *ReportCardPDFGeneratorEnhanced) scoreToPredicate(score float64) string {
	if score >= 90 {
		return "sangat_baik"
	} else if score >= 80 {
		return "baik"
	} else if score >= 70 {
		return "cukup"
	}
	return "kurang"
}
