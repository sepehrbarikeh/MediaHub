package repository


import (
	"gorm.io/gorm"
)


// تعریف مدل کاربر
type User struct {
    gorm.Model
    Name     string `json:"name"`
    Email    string `json:"email" gorm:"unique"`
    Password string `json:"-"`
	RoleID uint
	Role   Role
}

type Media struct {
	gorm.Model
	Title       string
	Description string
	FileName    string
	FilePath    string
	MimeType    string
	UserID      uint
	//UploadedAt  time.Time
}

type Permission struct {
	gorm.Model
	Name  string `gorm:"unique;not null"`
	Roles []Role `gorm:"many2many:role_permissions"`
}

type Role struct {
	gorm.Model
	Name        string       `gorm:"unique;not null"`
	Permissions []Permission `gorm:"many2many:role_permissions"`
	Users       []User
}
