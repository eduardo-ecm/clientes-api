package dtos

/*
	Classe (struct) usada para representar os dados de saída
	relacionados a um cliente.
*/
type ClienteResponseDTO struct {

	//Atributos da classe
	ID			uint		`json:"id"`
	Nome		string		`json:"nome"`
	Email		string		`json:"email"`
	Telefone	string		`json:"telefone"`
}