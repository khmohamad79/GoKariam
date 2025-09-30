package main

import (
	"context"
	"fmt"
	"gorm.io/gorm"
    "gorm.io/driver/sqlite"
	_ "modernc.org/sqlite"
)
type Book struct {
	gorm.Model
	Title string
	Writer string
	PublishYear int16
}

func main() {
	db := connectSqliteDatabase("test.db");
	ctx := context.Background()
	
	db.AutoMigrate(&Book{})

	logMessage("Storing a book...")
	Create(db, ctx, &Book{Title: "Book1", Writer: "Writer1", PublishYear: 2010})
}

// DB functions
func connectSqliteDatabase(dbPath string) *gorm.DB {
	db, err := gorm.Open(sqlite.Dialector{DriverName: "sqlite", DSN: dbPath}, &gorm.Config{})
	if err != nil {
		logPanic("Failed to connect to database. " + err.Error())
	}

	return db
}

func Create[T any](db *gorm.DB, ctx context.Context, model *T) {
	err := gorm.G[T](db).Create(ctx, model)
	if (err != nil) {
		logError(err.Error())
	}
}


// Logger functions
func logMessage(message string) {
	fmt.Printf("Message: %v\n", message)
}

func logWarning(message string) {
	fmt.Printf("Warning: %v\n", message)
}

func logError(message string) {
	fmt.Printf("Error: %v\n", message)
}

func logPanic(message string) {
	fmt.Printf("Panic: %v\n", message)
	panic(message)
}
