package repository

import (
	"siakad-backend/internal/domain"
	"time"

	"gorm.io/gorm"
)

type teacherAttendanceRepository struct {
	db *gorm.DB
}

func NewTeacherAttendanceRepository(db *gorm.DB) domain.TeacherAttendanceRepository {
	return &teacherAttendanceRepository{db: db}
}

func (r *teacherAttendanceRepository) Create(attendance *domain.TeacherAttendance) error {
	return r.db.Create(attendance).Error
}

func (r *teacherAttendanceRepository) FindAll() ([]domain.TeacherAttendance, error) {
	var attendances []domain.TeacherAttendance
	err := r.db.Preload("Teacher").Order("date DESC").Find(&attendances).Error
	return attendances, err
}

func (r *teacherAttendanceRepository) FindByID(id int) (*domain.TeacherAttendance, error) {
	var attendance domain.TeacherAttendance
	err := r.db.Preload("Teacher").First(&attendance, id).Error
	if err != nil {
		return nil, err
	}
	return &attendance, nil
}

func (r *teacherAttendanceRepository) FindByTeacher(teacherID int) ([]domain.TeacherAttendance, error) {
	var attendances []domain.TeacherAttendance
	err := r.db.Where("teacher_id = ?", teacherID).
		Preload("Teacher").
		Order("date DESC").Find(&attendances).Error
	return attendances, err
}

func (r *teacherAttendanceRepository) FindByDate(date time.Time) ([]domain.TeacherAttendance, error) {
	var attendances []domain.TeacherAttendance
	err := r.db.Where("DATE(date) = ?", date.Format("2006-01-02")).
		Preload("Teacher").
		Order("teacher_id ASC").Find(&attendances).Error
	return attendances, err
}

func (r *teacherAttendanceRepository) FindByTeacherAndDate(teacherID int, date time.Time) (*domain.TeacherAttendance, error) {
	var attendance domain.TeacherAttendance
	err := r.db.Where("teacher_id = ? AND DATE(date) = ?", teacherID, date.Format("2006-01-02")).
		Preload("Teacher").
		First(&attendance).Error
	if err != nil {
		return nil, err
	}
	return &attendance, nil
}

func (r *teacherAttendanceRepository) FindByDateRange(teacherID int, startDate, endDate time.Time) ([]domain.TeacherAttendance, error) {
	var attendances []domain.TeacherAttendance
	query := r.db.Where("teacher_id = ?", teacherID)
	
	if !startDate.IsZero() {
		query = query.Where("date >= ?", startDate.Format("2006-01-02"))
	}
	if !endDate.IsZero() {
		query = query.Where("date <= ?", endDate.Format("2006-01-02"))
	}
	
	err := query.Preload("Teacher").Order("date DESC").Find(&attendances).Error
	return attendances, err
}

func (r *teacherAttendanceRepository) Update(attendance *domain.TeacherAttendance) error {
	return r.db.Save(attendance).Error
}

func (r *teacherAttendanceRepository) Delete(id int) error {
	return r.db.Delete(&domain.TeacherAttendance{}, id).Error
}

func (r *teacherAttendanceRepository) GetRecap(teacherID int, startDate, endDate time.Time) (*domain.TeacherAttendanceRecap, error) {
	var recap domain.TeacherAttendanceRecap
	
	query := r.db.Model(&domain.TeacherAttendance{}).
		Select("teacher_id, COUNT(*) as total_days, "+
			"SUM(CASE WHEN status = 'hadir' THEN 1 ELSE 0 END) as total_hadir, "+
			"SUM(CASE WHEN status = 'cuti' THEN 1 ELSE 0 END) as total_cuti, "+
			"SUM(CASE WHEN status = 'sakit' THEN 1 ELSE 0 END) as total_sakit, "+
			"SUM(CASE WHEN status = 'izin' THEN 1 ELSE 0 END) as total_izin, "+
			"SUM(CASE WHEN status = 'alpa' THEN 1 ELSE 0 END) as total_alpa, "+
			"SUM(CASE WHEN is_late = true THEN 1 ELSE 0 END) as total_late").
		Where("teacher_id = ?", teacherID).
		Group("teacher_id")
	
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
	
	// Get teacher name
	var teacher domain.Teacher
	if err := r.db.First(&teacher, teacherID).Error; err == nil {
		recap.TeacherName = teacher.FullName
	}
	recap.TeacherID = teacherID
	
	return &recap, nil
}
