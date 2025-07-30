package repository

import "log"

func (p PostgresDB) Migrate() {
	err := p.DB.AutoMigrate(&User{}, &Media{})
	if err != nil {
		log.Fatal("❌ Migration failed:", err)
	}
	log.Println("✅ Migration completed.")
}
