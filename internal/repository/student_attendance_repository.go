package repository

import (
	"siakad-backend/internal/domain"
	"time"

	"gorm.io/gorm"
)

type studentAttendanceRepository struct {
	db *gorm.DB
}

func NewStudentAttendanceRepository(db *gorm.DB) domain.StudentAttendanceRepository {
	return &studentAttendanceRepository{db: db}
}

func (r *studentAttendanceRepository) Create(attendance *domain.StudentAttendance) error {
	return r.db.Create(attendance).Error
}

func (r *studentAttendanceRepository) BulkCreate(attendances []domain.StudentAttendance) error {
	return r.db.Create(&attendances).Error
}

func (r *studentAttendanceRepository) FindAll() ([]domain.StudentAttendance, error) {
	var attendances []domain.StudentAttendance
	err := r.db.Preload("Student.Class").Preload("Student").Preload("Class").Order("date DESC").Find(&attendances).Error
	return attendances, err
}

func (r *studentAttendanceRepository) FindByID(id int) (*domain.StudentAttendance, error) {
	var attendance domain.StudentAttendance
	err := r.db.Preload("Student.Class").Preload("Student").Preload("Class").First(&attendance, id).Error
	if err != nil {
		return nil, err
	}
	return &attendance, nil
}

func (r *studentAttendanceRepository) FindByStudent(studentID int) ([]domain.StudentAttendance, error) {
	var attendances []domain.StudentAttendance
	err := r.db.Where("student_id = ?", studentID).
		Preload("Student.Class").Preload("Student").Preload("Class").
		Order("date DESC").Find(&attendances).Error
	return attendances, err
}

func (r *studentAttendanceRepository) FindByClass(classID int, date time.Time) ([]domain.StudentAttendance, error) {
	var attendances []domain.StudentAttendance
	err := r.db.Where("class_id = ? AND DATE(date) = ?", classID, date.Format("2006-01-02")).
		Preload("Student.Class").Preload("Student").Preload("Class").
		Order("student_id ASC").Find(&attendances).Error
	return attendances, err
}

func (r *studentAttendanceRepository) FindByDateRange(studentID int, startDate, endDate time.Time) ([]domain.StudentAttendance, error) {
	var attendances []domain.StudentAttendance
	query := r.db.Where("student_id = ?", studentID)
	
	if !startDate.IsZero() {
		query = query.Where("date >= ?", startDate.Format("2006-01-02"))
	}
	if !endDate.IsZero() {
		query = query.Where("date <= ?", endDate.Format("2006-01-02"))
	}
	
	err := query.Preload("Student").Preload("Class").Order("date DESC").Find(&attendances).Error
	return attendances, err
}

func (r *studentAttendanceRepository) Update(attendance *domain.StudentAttendance) error {
	return r.db.Save(attendance).Error
}

func (r *studentAttendanceRepository) Delete(id int) error {
	return r.db.Delete(&domain.StudentAttendance{}, id).Error
}

func (r *studentAttendanceRepository) GetRecap(studentID int, startDate, endDate time.Time) (*domain.StudentAttendanceRecap, error) {
	var recap domain.StudentAttendanceRecap
	
	query := r.db.Model(&domain.StudentAttendance{}).
		Select("student_id, COUNT(*) as total_days, "+
			"SUM(CASE WHEN status = 'hadir' THEN 1 ELSE 0 END) as total_hadir, "+
			"SUM(CASE WHEN status = 'sakit' THEN 1 ELSE 0 END) as total_sakit, "+
			"SUM(CASE WHEN status = 'izin' THEN 1 ELSE 0 END) as total_izin, "+
			"SUM(CASE WHEN status = 'alpa' THEN 1 ELSE 0 END) as total_alpa").
		Where("student_id = ?", studentID).
		Group("student_id")
	
	if !startDate.IsZero() {
		query = query.Where("date >= ?", startDate.Format("2006-01-02"))
	}
	if !endDate.IsZero() {
		query = query.Where("date <= ?", endDate.Format("2006-01-02"))
	}
	
	err := query.Scan(&recap).Error
	if err != nil {
		return nil, err
	}
	
	// Calculate attendance rate
	if recap.TotalDays > 0 {
		recap.AttendanceRate = (float64(recap.TotalHadir) / float64(recap.TotalDays)) * 100
	}
	
	// Get student name
	var student domain.Student
	if err := r.db.First(&student, studentID).Error; err == nil {
		recap.StudentName = student.FullName
	}
	recap.StudentID = studentID
	
	return &recap, nil
}

func (r *studentAttendanceRepository) GetClassRecap(classID int, startDate, endDate time.Time) ([]domain.StudentAttendanceRecap, error) {
	var recaps []domain.StudentAttendanceRecap
	
	query := r.db.Model(&domain.StudentAttendance{}).
		Select("student_attendances.student_id, students.full_name as student_name, "+
			"COUNT(*) as total_days, "+
			"SUM(CASE WHEN student_attendances.status = 'hadir' THEN 1 ELSE 0 END) as total_hadir, "+
			"SUM(CASE WHEN student_attendances.status = 'sakit' THEN 1 ELSE 0 END) as total_sakit, "+
			"SUM(CASE WHEN student_attendances.status = 'izin' THEN 1 ELSE 0 END) as total_izin, "+
			"SUM(CASE WHEN student_attendances.status = 'alpa' THEN 1 ELSE 0 END) as total_alpa").
		Joins("JOIN students ON students.id = student_attendances.student_id").
		Where("student_attendances.class_id = ?", classID).
		Group("student_attendances.student_id, students.full_name")
	
	if !startDate.IsZero() {
		query = query.Where("student_attendances.date >= ?", startDate.Format("2006-01-02"))
	}
	if !endDate.IsZero() {
		query = query.Where("student_attendances.date <= ?", endDate.Format("2006-01-02"))
	}
	
	err := query.Scan(&recaps).Error
	if err != nil {
		return nil, err
	}
	
	// Calculate attendance rates
	for i := range recaps {
		if recaps[i].TotalDays > 0 {
			recaps[i].AttendanceRate = (float64(recaps[i].TotalHadir) / float64(recaps[i].TotalDays)) * 100
		}
	}
	
	return recaps, nil
}
