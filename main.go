package main

import (
	"log"
	"os"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	db, err := openDB("bookshop.db?_foreign_keys=on")
	if err != nil {
		log.Fatal(err)
	}

	// go run . createuser <username> <password>   (manage.py createsuperuser)
	if len(os.Args) == 4 && os.Args[1] == "createuser" {
		if _, err := createUser(db, os.Args[2], os.Args[3]); err != nil {
			log.Fatal(err)
		}
		log.Println("user created:", os.Args[2])
		return
	}

	secret := os.Getenv("SECRET_KEY")
	if secret == "" {
		log.Fatal("SECRET_KEY is not set")
	}
	log.Fatal(newRouter(db, []byte(secret)).Run("127.0.0.1:8000")) // manage.py runserver
}

// openDB is settings.DATABASES plus "manage.py migrate".
func openDB(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{TranslateError: true})
	if err != nil {
		return nil, err
	}
	return db, db.AutoMigrate(&Author{}, &Publisher{}, &Book{}, &User{}, &Token{})
}
