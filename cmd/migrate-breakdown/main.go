package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// Database configuration from .env or defaults
	dbUser := getEnv("DB_USER", "root")
	dbPass := getEnv("DB_PASS", "")
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "3306")
	dbName := getEnv("DB_NAME", "siakad_sd")

	// Build DSN - handle empty password
	var dsn string
	if dbPass == "" {
		dsn = fmt.Sprintf("%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			dbUser, dbHost, dbPort, dbName)
	} else {
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			dbUser, dbPass, dbHost, dbPort, dbName)
	}

	fmt.Printf("Connecting to %s@%s:%s/%s...\n", dbUser, dbHost, dbPort, dbName)

	// Connect to database
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}

	fmt.Println("✅ Connected to database")
	fmt.Println("")
	fmt.Println("🔧 Running migration: Add breakdown scores to final_grades")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("")

	// Execute migration SQL
	migrations := []string{
		"ALTER TABLE final_grades ADD COLUMN daily_score DECIMAL(5,2) DEFAULT NULL COMMENT 'Nilai Penilaian Harian (PH)' AFTER subject_id",
		"ALTER TABLE final_grades ADD COLUMN midterm_score DECIMAL(5,2) DEFAULT NULL COMMENT 'Nilai Ujian Tengah Semester (UTS)' AFTER daily_score",
		"ALTER TABLE final_grades ADD COLUMN final_exam_score DECIMAL(5,2) DEFAULT NULL COMMENT 'Nilai Ujian Akhir Semester (UAS)' AFTER midterm_score",
	}

	successCount := 0
	for i, migration := range migrations {
		fmt.Printf("   Step %d/3: ", i+1)
		
		if err := db.Exec(migration).Error; err != nil {
			// Check if it's a duplicate column error (which is OK)
			if strings.Contains(err.Error(), "Duplicate column") {
				fmt.Println("⏭️  Already exists (skipped)")
				successCount++
			} else {
				fmt.Printf("❌ FAILED\n")
				fmt.Printf("      Error: %v\n", err)
			}
		} else {
			fmt.Println("✅ SUCCESS")
			successCount++
		}
	}

	fmt.Println("")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("")

	if successCount == len(migrations) {
		fmt.Println("✅ Migration completed successfully!")
		fmt.Println("")
		fmt.Println("📊 Verifying columns...")
		
		// Verify columns exist
		var result []map[string]interface{}
		db.Raw("SHOW COLUMNS FROM final_grades LIKE '%score%'").Scan(&result)
		
		for _, col := range result {
			fmt.Printf("   ✓ %s (%s)\n", col["Field"], col["Type"])
		}
		
		fmt.Println("")
		fmt.Println("🎉 All done! You can now:")
		fmt.Println("   1. Restart backend")
		fmt.Println("   2. Re-calculate final grades")
		fmt.Println("   3. Check raport detail page")
	} else {
		fmt.Println("⚠️  Some migrations failed")
		os.Exit(1)
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
