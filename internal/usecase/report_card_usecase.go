package usecase

import (
	"encoding/json"
	"errors"
	"siakad-backend/internal/domain"
	"time"
)

type reportCardUsecase struct {
	repo                     domain.ReportCardRepository
	finalGradeRepo           domain.FinalGradeRepository
	attitudeGradeRepo        domain.AttitudeGradeRepository
	studentExtracurricularRepo domain.StudentExtracurricularRepository
	studentAttendanceRepo    domain.StudentAttendanceRepository
}

func NewReportCardUsecase(
	repo domain.ReportCardRepository,
	finalGradeRepo domain.FinalGradeRepository,
	attitudeGradeRepo domain.AttitudeGradeRepository,
	studentExtracurricularRepo domain.StudentExtracurricularRepository,
	studentAttendanceRepo domain.StudentAttendanceRepository,
) domain.ReportCardUsecase {
	return &reportCardUsecase{
		repo:                       repo,
		finalGradeRepo:             finalGradeRepo,
		attitudeGradeRepo:          attitudeGradeRepo,
		studentExtracurricularRepo: studentExtracurricularRepo,
		studentAttendanceRepo:      studentAttendanceRepo,
	}
}

// Generate report card for a student
func (u *reportCardUsecase) Generate(studentID uint, academicYear, semester string) error {
	// Get final grades
	finalGrades, err := u.finalGradeRepo.FindByStudent(studentID, academicYear, semester)
	if err != nil || len(finalGrades) == 0 {
		return errors.New("no final grades found for this student")
	}

	// Calculate average score
	var totalScore float64
	for _, grade := range finalGrades {
		totalScore += grade.FinalScore
	}
	averageScore := totalScore / float64(len(finalGrades))

	// Get attendance summary
	attendances, err := u.studentAttendanceRepo.FindByStudent(int(studentID))
	absenceCount := make(map[string]int)
	if err == nil {
		for _, att := range attendances {
			absenceCount[att.Status]++
		}
	}

	absenceJSON, _ := json.Marshal(absenceCount)

	// Check if report card already exists
	existing, _ := u.repo.FindByStudent(studentID, academicYear, semester)
	
	if existing != nil {
		// Update existing report card
		existing.AverageScore = &averageScore
		existing.TotalAbsences = string(absenceJSON)
		return u.repo.Update(existing)
	}

	// Create new report card
	classID := finalGrades[0].ClassID
	reportCard := &domain.ReportCard{
		StudentID:     studentID,
		ClassID:       classID,
		AcademicYear:  academicYear,
		Semester:      semester,
		AverageScore:  &averageScore,
		TotalAbsences: string(absenceJSON),
		Status:        "draft",
	}

	return u.repo.Create(reportCard)
}

// Generate report cards for all students in a class
func (u *reportCardUsecase) GenerateByClass(classID uint, academicYear, semester string) error {
	// Get all final grades in the class
	finalGrades, err := u.finalGradeRepo.FindAll(classID, academicYear, semester)
	if err != nil {
		return err
	}

	// Get unique student IDs
	studentIDs := make(map[uint]bool)
	for _, grade := range finalGrades {
		studentIDs[grade.StudentID] = true
	}

	// Generate report card for each student
	for studentID := range studentIDs {
		if err := u.Generate(studentID, academicYear, semester); err != nil {
			// Log error but continue with other students
			continue
		}
	}

	// Calculate rankings
	u.calculateRankings(classID, academicYear, semester)

	return nil
}

// Calculate class rankings
func (u *reportCardUsecase) calculateRankings(classID uint, academicYear, semester string) error {
	reportCards, err := u.repo.FindAll(classID, academicYear, semester)
	if err != nil {
		return err
	}

	// Sort by average score (descending)
	for i := 0; i < len(reportCards); i++ {
		for j := i + 1; j < len(reportCards); j++ {
			if reportCards[i].AverageScore != nil && reportCards[j].AverageScore != nil {
				if *reportCards[j].AverageScore > *reportCards[i].AverageScore {
					reportCards[i], reportCards[j] = reportCards[j], reportCards[i]
				}
			}
		}
	}

	// Assign rankings
	for i, card := range reportCards {
		rank := i + 1
		card.ClassRank = &rank
		card.ParallelRank = &rank // TODO: Calculate parallel rank across classes
		u.repo.Update(&card)
	}

	return nil
}

func (u *reportCardUsecase) GetAll(classID uint, academicYear, semester string) ([]domain.ReportCard, error) {
	return u.repo.FindAll(classID, academicYear, semester)
}

func (u *reportCardUsecase) GetByStudent(studentID uint, academicYear, semester string) (*domain.ReportCardDetail, error) {
	reportCard, err := u.repo.FindByStudent(studentID, academicYear, semester)
	if err != nil {
		return nil, err
	}

	// Get final grades
	finalGrades, _ := u.finalGradeRepo.FindByStudent(studentID, academicYear, semester)

	// Get attitude grades
	attitudeGrades, _ := u.attitudeGradeRepo.FindByStudent(studentID, academicYear, semester)

	// Get extracurriculars
	extracurriculars, _ := u.studentExtracurricularRepo.FindByStudent(studentID, academicYear, semester)

	return &domain.ReportCardDetail{
		ReportCard:       reportCard,
		FinalGrades:      finalGrades,
		AttitudeGrades:   attitudeGrades,
		Extracurriculars: extracurriculars,
	}, nil
}

func (u *reportCardUsecase) GetByID(id uint) (*domain.ReportCardDetail, error) {
	reportCard, err := u.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Get final grades
	finalGrades, _ := u.finalGradeRepo.FindByStudent(reportCard.StudentID, reportCard.AcademicYear, reportCard.Semester)

	// Get attitude grades
	attitudeGrades, _ := u.attitudeGradeRepo.FindByStudent(reportCard.StudentID, reportCard.AcademicYear, reportCard.Semester)

	// Get extracurriculars
	extracurriculars, _ := u.studentExtracurricularRepo.FindByStudent(reportCard.StudentID, reportCard.AcademicYear, reportCard.Semester)

	return &domain.ReportCardDetail{
		ReportCard:       reportCard,
		FinalGrades:      finalGrades,
		AttitudeGrades:   attitudeGrades,
		Extracurriculars: extracurriculars,
	}, nil
}

func (u *reportCardUsecase) Update(id uint, card *domain.ReportCard) error {
	existing, err := u.repo.FindByID(id)
	if err != nil {
		return err
	}

	existing.HomeroomNotes = card.HomeroomNotes
	existing.PrincipalNotes = card.PrincipalNotes

	return u.repo.Update(existing)
}

func (u *reportCardUsecase) Publish(id uint) error {
	card, err := u.repo.FindByID(id)
	if err != nil {
		return err
	}

	now := time.Now()
	card.Status = "published"
	card.PublishedAt = &now

	return u.repo.Update(card)
}

func (u *reportCardUsecase) Delete(id uint) error {
	return u.repo.Delete(id)
}
