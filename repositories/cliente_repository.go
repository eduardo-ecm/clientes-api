package repositories

import (
	"clientes-api/config"
	"clientes-api/entities"
)

// Declaração da classe ClienteRepository
type ClienteRepository struct{}

// Função para inserir um cliente no banco de dados
func (r *ClienteRepository) Create(cliente *entities.Cliente) error {
	return config.DB.Create(cliente).Error
}

// Função para atualizar um cliente no banco de dados
func (r *ClienteRepository) Update(cliente *entities.Cliente) error {
	return config.DB.Save(cliente).Error
}

// Função para deletar um cliente do banco de dados
func (r *ClienteRepository) Delete(cliente *entities.Cliente) error {
	return config.DB.Delete(cliente).Error
}

// Função para buscar um cliente pelo ID
func (r *ClienteRepository) FindByID(cliente *entities.Cliente, id uint) error {
	return config.DB.First(cliente, id).Error
}

// Função para buscar todos os clientes
func (r *ClienteRepository) FindAll(clientes *[]entities.Cliente) error {
	return config.DB.Find(clientes).Error
}
