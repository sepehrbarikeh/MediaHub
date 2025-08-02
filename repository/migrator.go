package repository

import "log"

func (p PostgresDB) Migrate() {
	err := p.DB.AutoMigrate(&User{}, &Media{}, &Role{}, &Permission{})
	if err != nil {
		log.Fatal("❌ Migration failed:", err)
	}
	log.Println("✅ Migration completed.")
}
