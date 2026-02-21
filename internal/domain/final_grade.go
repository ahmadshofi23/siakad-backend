package domain

import "time"

type FinalGrade struct {
	ID              uint     `json:"id" gorm:"primaryKey"`
	StudentID       uint     `json:"student_id" gorm:"not null"`
	Student         *Student `json:"student,omitempty" gorm:"foreignKey:StudentID"`
	ClassID         uint     `json:"class_id" gorm:"not null"`
	Class           *Class   `json:"class,omitempty" gorm:"foreignKey:ClassID"`
	SubjectID       uint     `json:"subject_id" gorm:"not null"`
	Subject         *Subject `json:"subject,omitempty" gorm:"foreignKey:SubjectID"`
	DailyScore      *float64 `json:"daily_score" gorm:"type:decimal(5,2)"`
	MidtermScore    *float64 `json:"midterm_score" gorm:"type:decimal(5,2)"`
	FinalExamScore  *float64 `json:"final_exam_score" gorm:"type:decimal(5,2)"`
	FinalScore      float64  `json:"final_score" gorm:"type:decimal(5,2);not null;default:0.00"`
	LetterGrade     string   `json:"letter_grade" gorm:"type:enum('A','B','C','D','E');not null"`
	Predicate       string   `json:"predicate" gorm:"type:enum('sangat_baik','baik','cukup','kurang');not null"`
	Description     string   `json:"description"`
	KKM             float64  `json:"kkm" gorm:"type:decimal(5,2);not null;default:70.00"`
	IsPassed        bool     `json:"is_passed" gorm:"not null;default:true"`
	AcademicYear    string   `json:"academic_year" gorm:"not null;default:'2024/2025'"`
	Semester        string   `json:"semester" gorm:"type:enum('ganjil','genap');not null;default:'ganjil'"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type FinalGradeUsecase interface {
	Calculate(studentID, classID uint, academicYear, semester string) error
	CalculateByClass(classID uint, academicYear, semester string) error
	GetAll(classID uint, academicYear, semester string) ([]FinalGrade, error)
	GetByStudent(studentID uint, academicYear, semester string) ([]FinalGrade, error)
	GetByID(id uint) (*FinalGrade, error)
	Update(id uint, grade *FinalGrade) error
	Delete(id uint) error
}

type FinalGradeRepository interface {
	Create(grade *FinalGrade) error
	FindAll(classID uint, academicYear, semester string) ([]FinalGrade, error)
	FindByStudent(studentID uint, academicYear, semester string) ([]FinalGrade, error)
	FindByID(id uint) (*FinalGrade, error)
	Update(grade *FinalGrade) error
	Delete(id uint) error
	DeleteByStudentSubject(studentID, subjectID uint, academicYear, semester string) error
}
