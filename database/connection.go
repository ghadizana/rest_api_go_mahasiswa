package database

import (
	"fmt"
	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/mysql"
	"go_mahasiswa/models"
)

var DB *gorm.DB
var err error

func InitDB() {
	dsn := "root:@tcp(127.0.0.1:3306)/go_mahasiswa_db?charset=utf8&parseTime=True&loc=Local"
	DB, err = gorm.Open("mysql", dsn)
	if err != nil {
		fmt.Println("Gagal membuka database:", err)
		return
	}

	DB.AutoMigrate(&models.Mahasiswa{})
}