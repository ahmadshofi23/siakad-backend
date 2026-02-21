package domain

import "time"

type Teacher struct {
	ID               uint      `json:"id" gorm:"primaryKey"`
	NIP              string    `json:"nip" gorm:"column:nip;unique"`
	NUPTK            string    `json:"nuptk" gorm:"column:nuptk;unique"`
	NIK              string    `json:"nik" gorm:"column:nik;unique;not null"`
	UserID           *uint     `json:"user_id" gorm:"column:user_id;unique"`
	User             *User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
	FullName         string    `json:"full_name" gorm:"column:full_name;not null"`
	Gender           string    `json:"gender" gorm:"column:gender;type:enum('L','P');not null"`
	BirthPlace       string    `json:"birth_place" gorm:"column:birth_place"`
	BirthDate        *time.Time `json:"birth_date" gorm:"column:birth_date"`
	Religion         *string   `json:"religion" gorm:"column:religion;type:enum('Islam','Kristen','Katolik','Hindu','Buddha','Konghucu')"`
	Address          string    `json:"address" gorm:"column:address"`
	Phone            string    `json:"phone" gorm:"column:phone"`
	Email            string    `json:"email" gorm:"column:email"`
	Photo            string    `json:"photo" gorm:"column:photo"`
	EducationLevel   string    `json:"education_level" gorm:"column:education_level"`
	Major            string    `json:"major" gorm:"column:major"`
	Certification    string    `json:"certification" gorm:"column:certification"`
	EmploymentStatus string    `json:"employment_status" gorm:"column:employment_status;type:enum('PNS','PPPK','GTY','GTT','Honorer')"`
	JoinDate         *time.Time `json:"join_date" gorm:"column:join_date"`
	IsActive         bool      `json:"is_active" gorm:"column:is_active;default:true"`
	CreatedAt        time.Time `json:"created_at" gorm:"column:created_at"`
	UpdatedAt        time.Time `json:"updated_at" gorm:"column:updated_at"`
}

type CreateTeacherRequest struct {
	NIP              string `json:"nip"`
	NUPTK            string `json:"nuptk"`
	NIK              string `json:"nik" validate:"required,len=16"`
	UserID           *uint  `json:"user_id"`
	FullName         string `json:"full_name" validate:"required,min=3,max=100"`
	Gender           string `json:"gender" validate:"required,oneof=L P"`
	BirthPlace       string `json:"birth_place"`
	BirthDate        string `json:"birth_date"`
	Religion         string `json:"religion" validate:"omitempty,oneof=Islam Kristen Katolik Hindu Buddha Konghucu"`
	Address          string `json:"address"`
	Phone            string `json:"phone" validate:"required"`
	Email            string `json:"email" validate:"omitempty,email"`
	EducationLevel   string `json:"education_level"`
	Major            string `json:"major"`
	Certification    string `json:"certification"`
	EmploymentStatus string `json:"employment_status" validate:"omitempty,oneof=PNS PPPK GTY GTT Honorer"`
	JoinDate         string `json:"join_date"`
}

type UpdateTeacherRequest struct {
	FullName         string `json:"full_name" validate:"required,min=3,max=100"`
	Gender           string `json:"gender" validate:"required,oneof=L P"`
	BirthPlace       string `json:"birth_place"`
	BirthDate        string `json:"birth_date"`
	Religion         string `json:"religion" validate:"omitempty,oneof=Islam Kristen Katolik Hindu Buddha Konghucu"`
	Address          string `json:"address"`
	Phone            string `json:"phone"`
	Email            string `json:"email" validate:"omitempty,email"`
	EducationLevel   string `json:"education_level"`
	Major            string `json:"major"`
	Certification    string `json:"certification"`
	EmploymentStatus string `json:"employment_status" validate:"omitempty,oneof=PNS PPPK GTY GTT Honorer"`
	IsActive         bool   `json:"is_active"`
}

type TeacherRepository interface {
	Create(teacher *Teacher) error
	FindByID(id uint) (*Teacher, error)
	FindByNIP(nip string) (*Teacher, error)
	FindByUserID(userID uint) (*Teacher, error)
	Update(teacher *Teacher) error
	Delete(id uint) error
	GetAll(page, perPage int, filters map[string]interface{}) ([]Teacher, int64, error)
}

type TeacherUsecase interface {
	Create(req *CreateTeacherRequest) (*Teacher, error)
	GetByID(id uint) (*Teacher, error)
	Update(id uint, req *UpdateTeacherRequest) (*Teacher, error)
	Delete(id uint) error
	GetAll(page, perPage int, filters map[string]interface{}) ([]Teacher, int64, error)
}
