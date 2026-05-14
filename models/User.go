package models

import "gorm.io/gorm"

type Usuario struct {
	gorm.Model

	Name   string  `json:"name"`
	Email  string  `json:"email"`
	Number float64 `json:"number"`

	Tasks []Task `gorm:"foreignKey:UsuarioID"`
}
