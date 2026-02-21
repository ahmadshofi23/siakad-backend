package repository

import (
	"siakad-backend/internal/domain"
	"time"

	"gorm.io/gorm"
)

type scheduleRepository struct {
	db *gorm.DB
}

func NewScheduleRepository(db *gorm.DB) domain.ScheduleRepository {
	return &scheduleRepository{db: db}
}

func (r *scheduleRepository) Create(schedule *domain.Schedule) error {
	return r.db.Create(schedule).Error
}

func (r *scheduleRepository) FindByID(id int) (*domain.Schedule, error) {
	var schedule domain.Schedule
	err := r.db.Preload("Class").Preload("Subject").Preload("Teacher").First(&schedule, id).Error
	if err != nil {
		return nil, err
	}
	return &schedule, nil
}

func (r *scheduleRepository) FindAll() ([]domain.Schedule, error) {
	var schedules []domain.Schedule
	err := r.db.Preload("Class").Preload("Subject").Preload("Teacher").
		Order("day_of_week ASC, start_time ASC").Find(&schedules).Error
	return schedules, err
}

func (r *scheduleRepository) FindByClass(classID int) ([]domain.Schedule, error) {
	var schedules []domain.Schedule
	err := r.db.Where("class_id = ? AND is_active = ?", classID, true).
		Preload("Class").Preload("Subject").Preload("Teacher").
		Order("day_of_week ASC, start_time ASC").Find(&schedules).Error
	return schedules, err
}

func (r *scheduleRepository) FindByTeacher(teacherID int) ([]domain.Schedule, error) {
	var schedules []domain.Schedule
	err := r.db.Where("teacher_id = ? AND is_active = ?", teacherID, true).
		Preload("Class").Preload("Subject").Preload("Teacher").
		Order("day_of_week ASC, start_time ASC").Find(&schedules).Error
	return schedules, err
}

func (r *scheduleRepository) FindByClassAndDay(classID int, day string) ([]domain.Schedule, error) {
	var schedules []domain.Schedule
	err := r.db.Where("class_id = ? AND day_of_week = ? AND is_active = ?", classID, day, true).
		Preload("Class").Preload("Subject").Preload("Teacher").
		Order("start_time ASC").Find(&schedules).Error
	return schedules, err
}

func (r *scheduleRepository) FindSemester(semester, academicYear string) ([]domain.Schedule, error) {
	var schedules []domain.Schedule
	err := r.db.Where("semester = ? AND academic_year = ? AND is_active = ?", semester, academicYear, true).
		Preload("Class").Preload("Subject").Preload("Teacher").
		Order("class_id ASC, day_of_week ASC, start_time ASC").Find(&schedules).Error
	return schedules, err
}

func (r *scheduleRepository) Update(schedule *domain.Schedule) error {
	return r.db.Save(schedule).Error
}

func (r *scheduleRepository) Delete(id int) error {
	return r.db.Delete(&domain.Schedule{}, id).Error
}

func (r *scheduleRepository) CheckConflict(schedule *domain.Schedule) (*domain.ScheduleConflict, error) {
	var conflicts []domain.Schedule

	// Parse times for comparison
	startTime, _ := time.Parse("15:04", schedule.StartTime)
	endTime, _ := time.Parse("15:04", schedule.EndTime)

	// Check teacher conflict
	query := r.db.Where("teacher_id = ? AND day_of_week = ? AND is_active = ?", schedule.TeacherID, schedule.DayOfWeek, true).
		Where("id != ?", schedule.ID)

	// Time overlap check
	var teacherConflicts []domain.Schedule
	query.Find(&teacherConflicts)

	for _, c := range teacherConflicts {
		cStart, _ := time.Parse("15:04", c.StartTime)
		cEnd, _ := time.Parse("15:04", c.EndTime)
		
		// Check if times overlap
		if (startTime.Before(cEnd) && endTime.After(cStart)) {
			conflicts = append(conflicts, c)
		}
	}

	if len(conflicts) > 0 {
		return &domain.ScheduleConflict{
			Type:    "teacher",
			Message: "Guru sudah memiliki jadwal pada waktu yang sama",
		}, nil
	}

	// Check room conflict if room is specified
	if schedule.Room != "" {
		var roomConflicts []domain.Schedule
		r.db.Where("room = ? AND day_of_week = ? AND is_active = ?", schedule.Room, schedule.DayOfWeek, true).
			Where("id != ?", schedule.ID).Find(&roomConflicts)

		for _, c := range roomConflicts {
			cStart, _ := time.Parse("15:04", c.StartTime)
			cEnd, _ := time.Parse("15:04", c.EndTime)
			
			if (startTime.Before(cEnd) && endTime.After(cStart)) {
				return &domain.ScheduleConflict{
					Type:    "room",
					Message: "Ruangan sudah digunakan pada waktu yang sama",
				}, nil
			}
		}
	}

	return nil, nil
}
