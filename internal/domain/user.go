package domain

import "time"

type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Username  string    `json:"username" gorm:"unique;not null"`
	Email     string    `json:"email" gorm:"unique;not null"`
	Password  string    `json:"-" gorm:"not null"`
	FullName  string    `json:"full_name" gorm:"not null"`
	Role      string    `json:"role" gorm:"type:enum('admin','kepala_sekolah','guru','staff_tu');not null"`
	Phone     string    `json:"phone"`
	Photo     string    `json:"photo"`
	IsActive  bool      `json:"is_active" gorm:"default:true"`
	LastLogin *time.Time `json:"last_login"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

type RegisterRequest struct {
	Username string `json:"username" validate:"required,min=3,max=50"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
	FullName string `json:"full_name" validate:"required,min=3,max=100"`
	Role     string `json:"role" validate:"required,oneof=admin kepala_sekolah guru staff_tu"`
	Phone    string `json:"phone"`
}

type UpdateProfileRequest struct {
	FullName string `json:"full_name" validate:"required,min=3,max=100"`
	Phone    string `json:"phone"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=6"`
}

type UserRepository interface {
	Create(user *User) error
	FindByID(id uint) (*User, error)
	FindByEmail(email string) (*User, error)
	FindByUsername(username string) (*User, error)
	Update(user *User) error
	Delete(id uint) error
	GetAll(page, perPage int) ([]User, int64, error)
	UpdateLastLogin(id uint) error
}

type UserUsecase interface {
	Register(req *RegisterRequest) (*User, error)
	Login(req *LoginRequest) (map[string]interface{}, error)
	GetProfile(id uint) (*User, error)
	UpdateProfile(id uint, req *UpdateProfileRequest) (*User, error)
	ChangePassword(id uint, req *ChangePasswordRequest) error
	GetAllUsers(page, perPage int) ([]User, int64, error)
	DeleteUser(id uint) error
}
