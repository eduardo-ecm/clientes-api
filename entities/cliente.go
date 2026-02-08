package entities

import "time"

/*
	Criando uma classe de entidade
	para Cliente com atributos
*/
type Cliente struct {

	ID			uint		`gorm:"primaryKey"`
	Nome		string		`gorm:"size:100;not null"`
	Email		string		`gorm:"size:50;unique;not null"`
	Telefone	string		`gorm:"size:20;not null"`
	CreatedAt	time.Time
	UpdatedAt	time.Time
}