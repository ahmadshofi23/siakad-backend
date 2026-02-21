package main

import (
"database/sql"
"fmt"
"log"
"os"

_ "github.com/go-sql-driver/mysql"
"github.com/joho/godotenv"
)

func main() {
godotenv.Load()

dbHost := os.Getenv("DB_HOST")
if dbHost == "" {
dbHost = "localhost"
}
dbPort := os.Getenv("DB_PORT")
if dbPort == "" {
dbPort = "3306"
}
dbUser := os.Getenv("DB_USER")
if dbUser == "" {
dbUser = "root"
}
dbPassword := os.Getenv("DB_PASSWORD")
dbName := os.Getenv("DB_NAME")
if dbName == "" {
dbName = "siakad_sd"
}

dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/", dbUser, dbPassword, dbHost, dbPort)
db, err := sql.Open("mysql", dsn)
if err != nil {
log.Fatalf("Failed to connect to MySQL: %v", err)
}
defer db.Close()

log.Println("Dropping database siakad_sd...")
_, err = db.Exec("DROP DATABASE IF EXISTS siakad_sd")
if err != nil {
log.Fatalf("Failed to drop database: %v", err)
}

log.Println("Database dropped successfully!")
}
