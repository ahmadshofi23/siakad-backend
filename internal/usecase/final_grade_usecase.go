package usecase

import (
	"errors"
	"siakad-backend/internal/domain"
)

type finalGradeUsecase struct {
	repo              domain.FinalGradeRepository
	studentGradeRepo  domain.StudentGradeRepository
	componentRepo     domain.GradeComponentRepository
	studentRepo       domain.StudentRepository
	subjectRepo       domain.SubjectRepository
}

func NewFinalGradeUsecase(
	repo domain.FinalGradeRepository,
	studentGradeRepo domain.StudentGradeRepository,
	componentRepo domain.GradeComponentRepository,
	studentRepo domain.StudentRepository,
	subjectRepo domain.SubjectRepository,
) domain.FinalGradeUsecase {
	return &finalGradeUsecase{
		repo:             repo,
		studentGradeRepo: studentGradeRepo,
		componentRepo:    componentRepo,
		studentRepo:      studentRepo,
		subjectRepo:      subjectRepo,
	}
}

// Calculate final grade for a student in a specific subject
func (u *finalGradeUsecase) Calculate(studentID, classID uint, academicYear, semester string) error {
	// Get all student grades
	grades, err := u.studentGradeRepo.FindByStudent(studentID, academicYear, semester)
	if err != nil {
		return err
	}

	if len(grades) == 0 {
		return errors.New("no grades found for this student")
	}

	// Get all components with weights
	components, err := u.componentRepo.FindAll(academicYear, semester)
	if err != nil {
		return err
	}

	// Group grades by subject
	subjectGrades := make(map[uint][]domain.StudentGrade)
	for _, grade := range grades {
		subjectGrades[grade.SubjectID] = append(subjectGrades[grade.SubjectID], grade)
	}

	// Calculate final grade for each subject
	for subjectID, subjectGradeList := range subjectGrades {
		// Calculate breakdown scores (PH, UTS, UAS)
		dailyScore, midtermScore, finalExamScore := u.calculateBreakdownScores(subjectGradeList, components)
		
		finalScore := u.calculateWeightedAverage(subjectGradeList, components)
		letterGrade := u.convertToLetterGrade(finalScore)
		predicate := u.convertToPredicate(finalScore)
		
		// Default KKM is 70, can be customized per subject
		kkm := 70.0
		isPassed := finalScore >= kkm

		// Delete existing final grade if any
		_ = u.repo.DeleteByStudentSubject(studentID, subjectID, academicYear, semester)

		// Create new final grade
		finalGrade := &domain.FinalGrade{
			StudentID:      studentID,
			ClassID:        classID,
			SubjectID:      subjectID,
			DailyScore:     dailyScore,
			MidtermScore:   midtermScore,
			FinalExamScore: finalExamScore,
			FinalScore:     finalScore,
			LetterGrade:    letterGrade,
			Predicate:      predicate,
			KKM:            kkm,
			IsPassed:       isPassed,
			AcademicYear:   academicYear,
			Semester:       semester,
		}

		if err := u.repo.Create(finalGrade); err != nil {
			return err
		}
	}

	return nil
}

// Calculate final grades for all students in a class
func (u *finalGradeUsecase) CalculateByClass(classID uint, academicYear, semester string) error {
	// Get all students in the class
	students, _, err := u.studentRepo.GetAll(1, 1000, map[string]interface{}{"class_id": classID})
	if err != nil {
		return err
	}

	for _, student := range students {
		if err := u.Calculate(student.ID, classID, academicYear, semester); err != nil {
			// Log error but continue with other students
			continue
		}
	}

	return nil
}

// Calculate weighted average based on component weights
func (u *finalGradeUsecase) calculateWeightedAverage(grades []domain.StudentGrade, components []domain.GradeComponent) float64 {
	// Create map of component weights
	componentWeights := make(map[uint]float64)
	for _, comp := range components {
		if comp.Weight > 0 {
			componentWeights[comp.ID] = comp.Weight
		}
	}

	var totalWeightedScore float64
	var totalWeight float64

	for _, grade := range grades {
		if weight, exists := componentWeights[grade.ComponentID]; exists && weight > 0 {
			totalWeightedScore += grade.Score * weight
			totalWeight += weight
		}
	}

	if totalWeight == 0 {
		return 0
	}

	return totalWeightedScore / totalWeight
}

// Calculate breakdown scores (PH, UTS, UAS) from grade components
func (u *finalGradeUsecase) calculateBreakdownScores(grades []domain.StudentGrade, components []domain.GradeComponent) (*float64, *float64, *float64) {
	// Create map of components by ID for quick lookup
	componentByID := make(map[uint]domain.GradeComponent)
	for _, comp := range components {
		componentByID[comp.ID] = comp
	}

	var dailyScores []float64
	var midtermScores []float64
	var finalExamScores []float64

	// Find scores for PH, UTS, UAS
	for _, grade := range grades {
		if comp, exists := componentByID[grade.ComponentID]; exists {
			// Check component name and categorize
			switch comp.Name {
			case "PH", "Penilaian Harian", "Ulangan Harian", "UH":
				dailyScores = append(dailyScores, grade.Score)
			case "UTS", "Ujian Tengah Semester":
				midtermScores = append(midtermScores, grade.Score)
			case "UAS", "Ujian Akhir Semester":
				finalExamScores = append(finalExamScores, grade.Score)
			}
		}
	}

	// Calculate average if multiple scores exist
	var dailyScore, midtermScore, finalExamScore *float64

	if len(dailyScores) > 0 {
		avg := calculateAverage(dailyScores)
		dailyScore = &avg
	}
	
	if len(midtermScores) > 0 {
		avg := calculateAverage(midtermScores)
		midtermScore = &avg
	}
	
	if len(finalExamScores) > 0 {
		avg := calculateAverage(finalExamScores)
		finalExamScore = &avg
	}

	return dailyScore, midtermScore, finalExamScore
}

// Helper function to calculate average
func calculateAverage(scores []float64) float64 {
	if len(scores) == 0 {
		return 0
	}
	var sum float64
	for _, score := range scores {
		sum += score
	}
	return sum / float64(len(scores))
}

// Convert numeric score to letter grade
func (u *finalGradeUsecase) convertToLetterGrade(score float64) string {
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

// Convert numeric score to predicate
func (u *finalGradeUsecase) convertToPredicate(score float64) string {
	if score >= 90 {
		return "sangat_baik"
	} else if score >= 80 {
		return "baik"
	} else if score >= 70 {
		return "cukup"
	}
	return "kurang"
}

func (u *finalGradeUsecase) GetAll(classID uint, academicYear, semester string) ([]domain.FinalGrade, error) {
	return u.repo.FindAll(classID, academicYear, semester)
}

func (u *finalGradeUsecase) GetByStudent(studentID uint, academicYear, semester string) ([]domain.FinalGrade, error) {
	return u.repo.FindByStudent(studentID, academicYear, semester)
}

func (u *finalGradeUsecase) GetByID(id uint) (*domain.FinalGrade, error) {
	return u.repo.FindByID(id)
}

func (u *finalGradeUsecase) Update(id uint, grade *domain.FinalGrade) error {
	existing, err := u.repo.FindByID(id)
	if err != nil {
		return err
	}

	existing.Description = grade.Description
	existing.KKM = grade.KKM
	existing.IsPassed = grade.FinalScore >= grade.KKM

	return u.repo.Update(existing)
}

func (u *finalGradeUsecase) Delete(id uint) error {
	return u.repo.Delete(id)
}
