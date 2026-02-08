package dtos

/*
	Classe (struct) usada para representar os dados de requisição
	relacionados a um cliente.
*/
type ClienteRequestDTO struct {

	//Atributos da classe
	Nome		string		`json:"nome" binding:"required"`
	Email		string		`json:"email" binding:"required,email"`
	Telefone	string		`json:"telefone" binding:"required"`
}