package repository

import "github.com/sepehr/mediahub/dto"

// CreateUser: ساخت کاربر جدید
func (p PostgresDB) CreateUser(user *User) error {
	return p.DB.Create(user).Error
}

// GetAllUsers: لیست تمام کاربران
func (p PostgresDB) GetAllUsers() ([]User, error) {
	var users []User
	err := p.DB.Find(&users).Error
	return users, err
}

//GetUSerByEmail گرقتن یک کاربر بار Email
func (p PostgresDB) GetUSerByEmail(email string) (*User, error) {
	var user User
	err := p.DB.Where("email = ?",email).First(&user).Error
	return &user, err
}

// GetUserByID: گرفتن یک کاربر با ID
func (p PostgresDB) GetUserByID(id uint) (*User, error) {
	var user User
	err := p.DB.First(&user, id).Error
	return &user, err
}

// UpdateUser: ویرایش کاربر
func (p PostgresDB) UpdateUser(id uint, user dto.UpdateReq) error {
	// فقط name و email آپدیت میشه، پسورد دست نمی‌خوره
	return p.DB.Model(&User{}).Where("id = ?", id).Updates(map[string]interface{}{
		"name":  user.Name,
		"email": user.Email,
	}).Error
}


// DeleteUser: حذف کاربر
func (p PostgresDB) DeleteUser(id uint) error {
	//soft delete
	//return p.DB.Delete(&User{}, id).Error

	// hard delete
	 return p.DB.Unscoped().Delete(&User{}, id).Error
}
