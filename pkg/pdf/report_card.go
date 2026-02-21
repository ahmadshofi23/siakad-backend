package pdf

import (
"fmt"
"github.com/jung-kurt/gofpdf"
"siakad-backend/internal/domain"
)

type ReportCardPDFGenerator struct {
pdf *gofpdf.Fpdf
}

// bytesWriter implements io.Writer for []byte
type bytesWriter struct {
buf *[]byte
}

func (w *bytesWriter) Write(p []byte) (n int, err error) {
*w.buf = append(*w.buf, p...)
return len(p), nil
}

func NewReportCardPDFGenerator() *ReportCardPDFGenerator {
pdf := gofpdf.New("P", "mm", "A4", "")
pdf.SetMargins(15, 15, 15)
pdf.SetAutoPageBreak(true, 15)

return &ReportCardPDFGenerator{
pdf: pdf,
}
}

func (g *ReportCardPDFGenerator) Generate(detail *domain.ReportCardDetail) ([]byte, error) {
g.pdf.AddPage()

// Header
g.addHeader(detail.ReportCard)

// Student Info
g.addStudentInfo(detail.ReportCard)

// Academic Grades Table
g.addGradesTable(detail.FinalGrades, detail.ReportCard)

// Attitude Grades
g.addAttitudeGrades(detail.AttitudeGrades)

// Extracurriculars
g.addExtracurriculars(detail.Extracurriculars)

// Notes Section
g.addNotes(detail.ReportCard)

// Signatures
g.addSignatures()

// Output PDF to bytes
var buf []byte
writer := &bytesWriter{buf: &buf}
err := g.pdf.Output(writer)
if err != nil {
return nil, err
}

return buf, nil
}

func (g *ReportCardPDFGenerator) addHeader(card *domain.ReportCard) {
g.pdf.SetFont("Arial", "B", 16)
g.pdf.CellFormat(0, 10, "RAPORT SISWA SEKOLAH DASAR", "0", 1, "C", false, 0, "")

g.pdf.SetFont("Arial", "", 12)
g.pdf.CellFormat(0, 8, "Tahun Ajaran "+card.AcademicYear, "0", 1, "C", false, 0, "")

semester := "Ganjil"
if card.Semester == "genap" {
semester = "Genap"
}
g.pdf.CellFormat(0, 8, "Semester "+semester, "0", 1, "C", false, 0, "")

g.pdf.Ln(5)
g.pdf.Line(15, g.pdf.GetY(), 195, g.pdf.GetY())
g.pdf.Ln(5)
}

func (g *ReportCardPDFGenerator) addStudentInfo(card *domain.ReportCard) {
g.pdf.SetFont("Arial", "", 11)

g.pdf.CellFormat(40, 7, "Nama Siswa", "0", 0, "L", false, 0, "")
g.pdf.CellFormat(3, 7, ":", "0", 0, "L", false, 0, "")
studentName := "-"
if card.Student != nil {
studentName = card.Student.FullName
}
g.pdf.CellFormat(0, 7, studentName, "0", 1, "L", false, 0, "")

g.pdf.CellFormat(40, 7, "NISN", "0", 0, "L", false, 0, "")
g.pdf.CellFormat(3, 7, ":", "0", 0, "L", false, 0, "")
nisn := "-"
if card.Student != nil {
nisn = card.Student.NISN
}
g.pdf.CellFormat(0, 7, nisn, "0", 1, "L", false, 0, "")

g.pdf.CellFormat(40, 7, "Kelas", "0", 0, "L", false, 0, "")
g.pdf.CellFormat(3, 7, ":", "0", 0, "L", false, 0, "")
className := "-"
if card.Class != nil {
className = card.Class.Name
}
g.pdf.CellFormat(0, 7, className, "0", 1, "L", false, 0, "")

// Ranking
if card.ClassRank != nil {
g.pdf.CellFormat(40, 7, "Ranking Kelas", "0", 0, "L", false, 0, "")
g.pdf.CellFormat(3, 7, ":", "0", 0, "L", false, 0, "")
g.pdf.CellFormat(0, 7, fmt.Sprintf("%d", *card.ClassRank), "0", 1, "L", false, 0, "")
}

g.pdf.Ln(5)
}

func (g *ReportCardPDFGenerator) addGradesTable(grades []domain.FinalGrade, card *domain.ReportCard) {
g.pdf.SetFont("Arial", "B", 12)
g.pdf.CellFormat(0, 8, "NILAI MATA PELAJARAN", "0", 1, "L", false, 0, "")
g.pdf.Ln(2)

// Table header
g.pdf.SetFont("Arial", "B", 9)
g.pdf.SetFillColor(230, 230, 230)
g.pdf.CellFormat(10, 7, "No", "1", 0, "C", true, 0, "")
g.pdf.CellFormat(80, 7, "Mata Pelajaran", "1", 0, "C", true, 0, "")
g.pdf.CellFormat(25, 7, "Nilai", "1", 0, "C", true, 0, "")
g.pdf.CellFormat(25, 7, "Huruf", "1", 0, "C", true, 0, "")
g.pdf.CellFormat(40, 7, "Predikat", "1", 1, "C", true, 0, "")

// Table rows
g.pdf.SetFont("Arial", "", 9)
g.pdf.SetFillColor(255, 255, 255)

var totalScore float64
for i, grade := range grades {
subjectName := "-"
if grade.Subject != nil {
subjectName = grade.Subject.Name
}

finalScore := "-"
if grade.FinalScore > 0 {
finalScore = fmt.Sprintf("%.0f", grade.FinalScore)
totalScore += grade.FinalScore
}

letterGrade := grade.LetterGrade
if letterGrade == "" {
letterGrade = "-"
}

predicate := grade.Predicate
if predicate == "" {
predicate = "-"
}

g.pdf.CellFormat(10, 7, fmt.Sprintf("%d", i+1), "1", 0, "C", false, 0, "")
g.pdf.CellFormat(80, 7, subjectName, "1", 0, "L", false, 0, "")
g.pdf.CellFormat(25, 7, finalScore, "1", 0, "C", false, 0, "")
g.pdf.CellFormat(25, 7, letterGrade, "1", 0, "C", false, 0, "")
g.pdf.CellFormat(40, 7, predicate, "1", 1, "C", false, 0, "")
}

// Average
g.pdf.SetFont("Arial", "B", 10)
g.pdf.CellFormat(90, 7, "RATA-RATA", "1", 0, "R", true, 0, "")

avgScore := "-"
if card.AverageScore != nil {
avgScore = fmt.Sprintf("%.2f", *card.AverageScore)
} else if len(grades) > 0 {
avg := totalScore / float64(len(grades))
avgScore = fmt.Sprintf("%.2f", avg)
}

g.pdf.CellFormat(90, 7, avgScore, "1", 1, "C", true, 0, "")

g.pdf.Ln(5)
}

func (g *ReportCardPDFGenerator) addAttitudeGrades(grades []domain.AttitudeGrade) {
g.pdf.SetFont("Arial", "B", 12)
g.pdf.CellFormat(0, 8, "NILAI SIKAP", "0", 1, "L", false, 0, "")
g.pdf.Ln(2)

g.pdf.SetFont("Arial", "", 10)

for _, grade := range grades {
typeLabel := "Spiritual"
if grade.AspectType == "social" {
typeLabel = "Sosial"
}

gradeValue := grade.Grade
if gradeValue == "" {
gradeValue = "-"
}

g.pdf.CellFormat(40, 7, typeLabel, "0", 0, "L", false, 0, "")
g.pdf.CellFormat(3, 7, ":", "0", 0, "L", false, 0, "")
g.pdf.CellFormat(50, 7, gradeValue, "0", 1, "L", false, 0, "")

// Description on next line if exists
if grade.Description != "" {
g.pdf.Ln(1)
g.pdf.CellFormat(10, 6, "", "0", 0, "L", false, 0, "")
g.pdf.SetFont("Arial", "I", 9)
g.pdf.CellFormat(0, 6, grade.Description, "0", 1, "L", false, 0, "")
g.pdf.SetFont("Arial", "", 10)
}
}

g.pdf.Ln(5)
}

func (g *ReportCardPDFGenerator) addExtracurriculars(extracurriculars []domain.StudentExtracurricular) {
if len(extracurriculars) == 0 {
return
}

g.pdf.SetFont("Arial", "B", 12)
g.pdf.CellFormat(0, 8, "KEGIATAN EKSTRAKURIKULER", "0", 1, "L", false, 0, "")
g.pdf.Ln(2)

g.pdf.SetFont("Arial", "", 10)

for _, ekskul := range extracurriculars {
name := "-"
if ekskul.Extracurricular != nil {
name = ekskul.Extracurricular.Name
}

gradeValue := ekskul.Grade
if gradeValue == "" {
gradeValue = "-"
}

g.pdf.CellFormat(60, 7, name, "0", 0, "L", false, 0, "")
g.pdf.CellFormat(3, 7, ":", "0", 0, "L", false, 0, "")
g.pdf.CellFormat(0, 7, gradeValue, "0", 1, "L", false, 0, "")
}

g.pdf.Ln(5)
}

func (g *ReportCardPDFGenerator) addNotes(card *domain.ReportCard) {
g.pdf.SetFont("Arial", "B", 11)

// Homeroom teacher notes
g.pdf.CellFormat(0, 7, "Catatan Wali Kelas:", "0", 1, "L", false, 0, "")
g.pdf.SetFont("Arial", "", 10)

if card.HomeroomNotes != "" {
g.pdf.CellFormat(0, 6, card.HomeroomNotes, "0", 1, "L", false, 0, "")
} else {
g.pdf.CellFormat(0, 6, "-", "0", 1, "L", false, 0, "")
}

g.pdf.Ln(3)

// Principal notes
g.pdf.SetFont("Arial", "B", 11)
g.pdf.CellFormat(0, 7, "Catatan Kepala Sekolah:", "0", 1, "L", false, 0, "")
g.pdf.SetFont("Arial", "", 10)

if card.PrincipalNotes != "" {
g.pdf.CellFormat(0, 6, card.PrincipalNotes, "0", 1, "L", false, 0, "")
} else {
g.pdf.CellFormat(0, 6, "-", "0", 1, "L", false, 0, "")
}

g.pdf.Ln(5)
}

func (g *ReportCardPDFGenerator) addSignatures() {
g.pdf.SetFont("Arial", "", 10)

// Three columns for signatures
colWidth := 60.0

// Headers
g.pdf.CellFormat(colWidth, 7, "Orang Tua/Wali", "0", 0, "C", false, 0, "")
g.pdf.CellFormat(colWidth, 7, "Wali Kelas", "0", 0, "C", false, 0, "")
g.pdf.CellFormat(colWidth, 7, "Kepala Sekolah", "0", 1, "C", false, 0, "")

// Space for signatures
g.pdf.Ln(20)

// Signature lines
g.pdf.CellFormat(colWidth, 7, "(.....................)", "0", 0, "C", false, 0, "")
g.pdf.CellFormat(colWidth, 7, "(.....................)", "0", 0, "C", false, 0, "")
g.pdf.CellFormat(colWidth, 7, "(.....................)", "0", 1, "C", false, 0, "")
}
