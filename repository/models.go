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
