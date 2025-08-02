package seeder

import (
	"log"

	"github.com/sepehr/mediahub/pkg/constant"
	"github.com/sepehr/mediahub/repository"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

)

func SeedRolesAndPermissions(db *gorm.DB) error {

	permissions := []string{
		constant.PermMediaCreate,
		constant.PermMediaDelete,
		constant.PermUserList,
		constant.PermUserRoleUpdate,
		constant.PermUserView,
		constant.PermUserUpdate,
		constant.PermUserDelete,
	}


	for _, p := range permissions {
		db.FirstOrCreate(&repository.Permission{}, repository.Permission{Name: p})
	}

	// 2. دریافت همه پرمیشن‌ها برای نقش ادمین
	var allPermissions []repository.Permission
	db.Find(&allPermissions)

	// 3. ایجاد یا یافتن نقش admin و سینک پرمیشن‌ها
	var adminRole repository.Role
	db.FirstOrCreate(&adminRole, repository.Role{Name: "admin"})
	if err := db.Model(&adminRole).Association("Permissions").Replace(allPermissions); err != nil {
		return err
	}

	// 4. ایجاد یا یافتن نقش user با پرمیشن محدود
	var userPermissions []repository.Permission
	db.Where("name IN ?", []string{"media:create"}).Find(&userPermissions)

	var userRole repository.Role
	db.FirstOrCreate(&userRole, repository.Role{Name: "user"})
	if err := db.Model(&userRole).Association("Permissions").Replace(userPermissions); err != nil {
		return err
	}

	hashPass,_ := bcrypt.GenerateFromPassword([]byte("11223344"), bcrypt.DefaultCost)


	user := repository.User{
		Name: "admin",
		Email: "admin@gmail.com",
		Password:string(hashPass),
		RoleID: 1,
	}

	err := db.FirstOrCreate(&user).Error
	if err!= nil {
		log.Println("❌ Error in admin seeder")
	}


	log.Println("✅ Seeder completed with synced roles and permissions")
	return nil
}
