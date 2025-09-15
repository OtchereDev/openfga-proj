package models

import "time"

type User struct {
	ID                 uint      `json:"id,omitempty" gorm:"primary_key"`
	FirstName          string    `json:"first_name" validate:"required"`
	LastName           string    `json:"last_name" validate:"required"`
	Email              string    `json:"email" validate:"email"`
	Password           string    `json:"-"`
	PhoneNumber        string    `json:"phone_number" validate:"required,e164"`
	UserPassword       string    `json:"password,omitempty" validate:"required" gorm:"-"`
	LastLogin          time.Time `json:"last_login,omitempty"`
	IsDisabled         bool      `json:"is_disabled" gorm:"default:false"`
	IsDeleted          bool      `json:"is_deleted" gorm:"default:false"`
	Role               string    `json:"role" validate:"required"`
	TitleOnReport      string    `json:"title_on_report"`
	IsAdmin            bool      `json:"is_admin" gorm:"default:false"`
	CanVerify          bool      `json:"can_verify" gorm:"default:false"`
	IsProxy            bool      `json:"is_proxy" gorm:"default:false"`
	SpecialAppointment bool      `json:"special_appointment" gorm:"default:false"`
	CreatedAt          time.Time `json:"created_at,omitempty" gorm:"autoCreateTime"`
	UpdatedAt          time.Time `json:"updated_at,omitempty" gorm:"autoUpdateTime"`
}
