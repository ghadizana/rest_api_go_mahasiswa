package models

type Mahasiswa struct {
	Id int `json:"id" gorm:"primary_key"`
	Nama string `json:"nama"`
	Jurusan string `json:"jurusan"`
}



