package domain

import "time"

type Student struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	NISN            string    `json:"nisn" gorm:"unique;not null"`
	NIK             string    `json:"nik" gorm:"unique;not null"`
	FullName        string    `json:"full_name" gorm:"not null"`
	Nickname        string    `json:"nickname"`
	Gender          string    `json:"gender" gorm:"type:enum('L','P');not null"`
	BirthPlace      string    `json:"birth_place"`
	BirthDate       *time.Time `json:"birth_date"`
	Religion        *string   `json:"religion" gorm:"type:enum('Islam','Kristen','Katolik','Hindu','Buddha','Konghucu')"`
	Address         string    `json:"address"`
	Phone           string    `json:"phone"`
	Email           string    `json:"email"`
	Photo           string    `json:"photo"`
	ClassID         *uint     `json:"class_id"`
	Class           *Class    `json:"class,omitempty" gorm:"foreignKey:ClassID"`
	Status          string    `json:"status" gorm:"type:enum('aktif','pindah','mutasi','alumni');default:'aktif'"`
	AdmissionDate   *time.Time `json:"admission_date"`
	ParentName      string    `json:"parent_name"`
	ParentPhone     string    `json:"parent_phone"`
	ParentJob       string    `json:"parent_job"`
	ParentEducation string    `json:"parent_education"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type CreateStudentRequest struct {
	NISN            string `json:"nisn" validate:"required,len=10"`
	NIK             string `json:"nik" validate:"required,len=16"`
	FullName        string `json:"full_name" validate:"required,min=3,max=100"`
	Nickname        string `json:"nickname"`
	Gender          string `json:"gender" validate:"required,oneof=L P"`
	BirthPlace      string `json:"birth_place"`
	BirthDate       string `json:"birth_date"`
	Religion        string `json:"religion" validate:"omitempty,oneof=Islam Kristen Katolik Hindu Buddha Konghucu"`
	Address         string `json:"address"`
	Phone           string `json:"phone"`
	Email           string `json:"email" validate:"omitempty,email"`
	ClassID         *uint  `json:"class_id"`
	Status          string `json:"status" validate:"omitempty,oneof=aktif pindah mutasi alumni"`
	AdmissionDate   string `json:"admission_date"`
	ParentName      string `json:"parent_name" validate:"required"`
	ParentPhone     string `json:"parent_phone" validate:"required"`
	ParentJob       string `json:"parent_job"`
	ParentEducation string `json:"parent_education"`
}

type UpdateStudentRequest struct {
	FullName        string `json:"full_name" validate:"required,min=3,max=100"`
	Nickname        string `json:"nickname"`
	Gender          string `json:"gender" validate:"required,oneof=L P"`
	BirthPlace      string `json:"birth_place"`
	BirthDate       string `json:"birth_date"`
	Religion        string `json:"religion" validate:"omitempty,oneof=Islam Kristen Katolik Hindu Buddha Konghucu"`
	Address         string `json:"address"`
	Phone           string `json:"phone"`
	Email           string `json:"email" validate:"omitempty,email"`
	ClassID         *uint  `json:"class_id"`
	Status          string `json:"status" validate:"omitempty,oneof=aktif pindah mutasi alumni"`
	ParentName      string `json:"parent_name" validate:"required"`
	ParentPhone     string `json:"parent_phone" validate:"required"`
	ParentJob       string `json:"parent_job"`
	ParentEducation string `json:"parent_education"`
}

type StudentRepository interface {
	Create(student *Student) error
	FindByID(id uint) (*Student, error)
	FindByNISN(nisn string) (*Student, error)
	Update(student *Student) error
	Delete(id uint) error
	GetAll(page, perPage int, filters map[string]interface{}) ([]Student, int64, error)
}

type StudentUsecase interface {
	Create(req *CreateStudentRequest) (*Student, error)
	GetByID(id uint) (*Student, error)
	Update(id uint, req *UpdateStudentRequest) (*Student, error)
	Delete(id uint) error
	GetAll(page, perPage int, filters map[string]interface{}) ([]Student, int64, error)
}
