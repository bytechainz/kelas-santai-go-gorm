package database

import (
	"kelas-santai-go-gorm/entity"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB
func ConnectDB() {
	
	username := "root"
	password := "t4m412345"
	host := "127.0.0.1"
	port := "3306"
	databaseName := "go-kelas-santai"
	

	dsn := username + ":" + password + "@tcp(" + host + ":" + port + ")/" + databaseName + "?charset=utf8mb4&parseTime=True&loc=Local" 
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	
	if err != nil {
		panic("database not connecting")
	} else {
		println("connection open to database")
	}

	// DB = db

	db.AutoMigrate(
		&entity.People{},
	)

	DB = db // menggunakan setiap koneksi db di setiap package

	// "root:t4m412345@tcp(127.0.0.1:3306)/go-kelas-santai?charset=utf8mb4&parseTime=True&loc=Local"
}