package db

import (
	"fmt"
	"os"
	"regexp"

	"priceboost-backend/internal/logger"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

var DB *gorm.DB

// InitDB initializes GORM PostgreSQL connection and runs auto-migrations
func InitDB() (*gorm.DB, error) {
	// Read connection parameters from environment or use default
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "postgres")
	dbname := getEnv("DB_NAME", "priceboost")
	sslmode := getEnv("DB_SSLMODE", "disable")
	timezone := getEnv("DB_TIMEZONE", "Asia/Jakarta")

	// 1. Connect to system default database 'postgres' to check/create target database
	systemDSN := fmt.Sprintf("host=%s user=%s password=%s dbname=postgres port=%s sslmode=%s TimeZone=%s",
		host, user, password, port, sslmode, timezone)

	sysDB, err := gorm.Open(postgres.Open(systemDSN), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err == nil {
		var exists bool
		sysDB.Raw("SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = ?)", dbname).Scan(&exists)

		if !exists {
			logger.Info(fmt.Sprintf("Database '%s' does not exist. Creating it now...", dbname))
			// Sanitize dbname to prevent SQL injection since we can't use parameters for CREATE DATABASE
			safeDBName := regexp.MustCompile(`[^a-zA-Z0-9_]`).ReplaceAllString(dbname, "")
			if safeDBName != "" {
				err = sysDB.Exec(fmt.Sprintf("CREATE DATABASE %s", safeDBName)).Error
				if err != nil {
					logger.Warn(fmt.Sprintf("Warning: Failed to auto-create database '%s': %v. You may need to create it manually.", dbname, err))
				} else {
					logger.Info(fmt.Sprintf("Database '%s' created successfully.", dbname))
				}
			}
		}

		// Close system DB connection
		if sqlDB, err := sysDB.DB(); err == nil {
			sqlDB.Close()
		}
	}

	// 2. Connect to the actual target database
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		host, user, password, dbname, port, sslmode, timezone)

	config := &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Error), // Only log DB errors, no SQL dumps
	}

	db, err := gorm.Open(postgres.Open(dsn), config)
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	logger.Info("Database connection successfully established.")

	// Auto Migration for all tables
	err = db.AutoMigrate(&Session{}, &Shop{}, &Product{}, &ProductSnapshot{}, &SearchKeyword{}, &ProductKeyword{}, &ScrapeBatch{}, &PriceRecommendation{}, &User{})
	if err != nil {
		return nil, fmt.Errorf("failed to run auto-migrations: %w", err)
	}

	logger.Info("Database tables auto-migrated successfully.")

	// Seed default Super Admin account if not exists
	seedSuperAdmin(db)

	// Sanitize existing shops to comply with research ethics (anonymize merchant names)
	err = db.Model(&Shop{}).Where("name NOT LIKE 'Merchant_%'").Updates(map[string]interface{}{
		"name":       gorm.Expr("'Merchant_' || id"),
		"domain":     gorm.Expr("'merchant-' || id"),
		"avatar_url": "",
	}).Error
	if err != nil {
		logger.Warn(fmt.Sprintf("Failed to sanitize existing shops: %v", err))
	} else {
		logger.Info("Existing shops successfully sanitized for ethics compliance.")
	}

	DB = db
	return db, nil
}

// seedSuperAdmin seeds the initial super_admin account in the users table
func seedSuperAdmin(db *gorm.DB) {
	var count int64
	// Check if any super admin exists
	db.Model(&User{}).Where("role = ?", "super_admin").Count(&count)
	if count == 0 {
		logger.Info("No Super Admin found in database. Seeding default Super Admin account...")
		
		username := "superadmin"
		password := "superadmin123"
		
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			logger.Error(fmt.Sprintf("Failed to hash default Super Admin password: %v", err))
			return
		}
		
		superAdmin := User{
			Username:     username,
			PasswordHash: string(hashedPassword),
			Role:         "super_admin",
		}
		
		if err := db.Create(&superAdmin).Error; err != nil {
			logger.Error(fmt.Sprintf("Failed to seed default Super Admin account: %v", err))
		} else {
			logger.Info("Default Super Admin account successfully seeded. Username: superadmin / Password: superadmin123")
		}
	}
}

// getEnv gets an environment variable or falls back to a default value
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
