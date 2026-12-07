package database

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"incident-tracker/config"
	"incident-tracker/models"
)

// Connect відкриває з'єднання з PostgreSQL, перевіряє його та виконує авто-міграцію.
func Connect() (*gorm.DB, error) {
	host := config.Getenv("DB_HOST", "localhost")
	port := config.Getenv("DB_PORT", "5432")
	user := config.Getenv("DB_USER", "postgres")
	password := config.Getenv("DB_PASSWORD", "postgres")
	name := config.Getenv("DB_NAME", "postgres")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		host, user, password, name, port)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("не вдалося відкрити з'єднання: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("база даних не відповідає: %w", err)
	}
	log.Printf("[GORM] Connected to PostgreSQL successfully (host=%s:%s, db=%s)", host, port, name)

	if err := db.AutoMigrate(&models.User{}, &models.Incident{}); err != nil {
		return nil, fmt.Errorf("помилка авто-міграції: %w", err)
	}
	log.Println("[GORM] Auto-migration completed: 'users', 'incidents' tables are up to date.")

	return db, nil
}
