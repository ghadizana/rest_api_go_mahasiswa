package main

import (
	"github.com/gin-gonic/gin"
	"go_mahasiswa/controllers"
	"go_mahasiswa/database"
)

func main(){
	database.InitDB()

	r := gin.Default()

	r.POST("/mahasiswa", controllers.CreateMahasiswa)
	r.GET("/mahasiswa", controllers.GetAllMahasiswa)
	r.GET("/mahasiswa/:id", controllers.GetMahasiswaByID)
	r.PUT("/mahasiswa/:id", controllers.UpdateMahasiswa)
	r.DELETE("/mahasiswa/:id", controllers.DeleteMahasiswa)

	r.Run(":8080")
}