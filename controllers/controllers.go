package controllers

import (
	"go_mahasiswa/database"
	"go_mahasiswa/models"

	"github.com/gin-gonic/gin"
)

func CreateMahasiswa(c *gin.Context) {
	var mahasiswa models.Mahasiswa
	if err := c.ShouldBindJSON(&mahasiswa); err != nil {
		c.JSON(400, gin.H{"error": "Data tidak valid"})
		return
	}
	// Menyimpan data mahasiswa ke database
	if err := database.DB.Create(&mahasiswa).Error; err != nil {
		c.JSON(500, gin.H{"error": "Gagal menambahkan mahasiswa"})
		return
	}
	c.JSON(200, mahasiswa)
}

func GetAllMahasiswa(c *gin.Context) {
	var mahasiswa []models.Mahasiswa
	if err := database.DB.Find(&mahasiswa).Error; err != nil {
		c.JSON(500, gin.H{"error": "Gagal mengambil data mahasiswa"})
		return
	}
	c.JSON(200, mahasiswa)
}

func GetMahasiswaByID(c *gin.Context) {
	id := c.Param("id")
	var mahasiswa models.Mahasiswa
	if err := database.DB.First(&mahasiswa, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "Mahasiswa tidak ditemukan"})
		return
	}
	c.JSON(200, mahasiswa)
}

func UpdateMahasiswa(c *gin.Context) {
	id := c.Param("id")
	var mahasiswa models.Mahasiswa
	if err := database.DB.First(&mahasiswa, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "Mahasiswa tidak ditemukan"})
		return
	}


	if err := c.ShouldBindJSON(&mahasiswa); err != nil {
		c.JSON(400, gin.H{"error": "Data tidak valid"})
		return
	}

	if err := database.DB.Save(&mahasiswa).Error; err != nil {
		c.JSON(500, gin.H{"error": "Gagal mengupdate mahasiswa"})
		return
	}
	c.JSON(200, mahasiswa)
}

func DeleteMahasiswa(c *gin.Context) {
	id := c.Param("id")
	var mahasiswa models.Mahasiswa
	if err := database.DB.First(&mahasiswa, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "Mahasiswa tidak ditemukan"})
		return
	}

	if err := database.DB.Delete(&mahasiswa).Error; err !=  nil {
		c.JSON(500, gin.H{"error": "Gagal menghapus mahasiswa"})
		return
	}
	c.JSON(200, gin.H{"message": "Mahasiswa berhasil dihapus"})
}