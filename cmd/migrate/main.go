package main

import (
"database/sql"
"fmt"
"io/ioutil"
"log"
"os"
"path/filepath"
"sort"

_ "github.com/go-sql-driver/mysql"
"github.com/joho/godotenv"
)

func main() {
// Load .env file
if err := godotenv.Load(); err != nil {
log.Println("No .env file found, using environment variables")
}

dbHost := getEnv("DB_HOST", "localhost")
dbPort := getEnv("DB_PORT", "3306")
dbUser := getEnv("DB_USER", "root")
dbPassword := getEnv("DB_PASSWORD", "")
dbName := getEnv("DB_NAME", "siakad_sd")

// Connect to MySQL (without database)
dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/", dbUser, dbPassword, dbHost, dbPort)
db, err := sql.Open("mysql", dsn)
if err != nil {
log.Fatalf("Failed to connect to MySQL: %v", err)
}
defer db.Close()

// Test connection
if err := db.Ping(); err != nil {
log.Fatalf("Failed to ping MySQL: %v\nMake sure XAMPP MySQL is running!", err)
}

// Create database if not exists
log.Println("Creating database if not exists...")
_, err = db.Exec(fmt.Sprintf("CREATE DATABASE IF NOT EXISTS %s CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", dbName))
if err != nil {
log.Fatalf("Failed to create database: %v", err)
}

// Select database
_, err = db.Exec(fmt.Sprintf("USE %s", dbName))
if err != nil {
log.Fatalf("Failed to select database: %v", err)
}

// Get all migration files
files, err := filepath.Glob("migrations/*.sql")
if err != nil {
log.Fatalf("Failed to read migrations directory: %v", err)
}

sort.Strings(files)

// Run migrations
log.Println("Running migrations...")
for _, file := range files {
log.Printf("Running migration: %s\n", file)

content, err := ioutil.ReadFile(file)
if err != nil {
log.Fatalf("Failed to read migration file %s: %v", file, err)
}

_, err = db.Exec(string(content))
if err != nil {
log.Fatalf("Failed to execute migration %s: %v", file, err)
}

log.Printf("✓ Migration %s completed successfully\n", file)
}

log.Println("\n✅ All migrations completed successfully!")
log.Printf("Database '%s' is ready to use.\n", dbName)
}

func getEnv(key, defaultValue string) string {
if value := os.Getenv(key); value != "" {
return value
}
return defaultValue
}
