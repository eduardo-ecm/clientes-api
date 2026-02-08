package services

import (
	"clientes-api/dtos"
	"clientes-api/entities"
	"clientes-api/repositories"
)

/*
Declarando a classe de serviço para Cliente.
*/
type ClienteService struct {
	//Atributo que referencia o repositório de Cliente
	repository repositories.ClienteRepository
}

// Função para cadastrar um novo cliente
func (s *ClienteService) Criar(dto dtos.ClienteRequestDTO) (dtos.ClienteResponseDTO, error) {

	//Mapeando os dados do DTO para a entidade
	cliente := entities.Cliente{
		Nome:     dto.Nome,     //Capturando o nome do cliente
		Email:    dto.Email,    //Capturando o email do cliente
		Telefone: dto.Telefone, //Capturando o telefone do cliente
	}

	//Chamando o repositório para salvar o cliente no banco de dados
	err := s.repository.Create(&cliente)

	//Verificando se houve erro ao salvar o cliente
	if err != nil {
		return dtos.ClienteResponseDTO{}, err
	}

	//Mapeando os dados da entidade para o DTO de resposta
	responseDTO := dtos.ClienteResponseDTO{
		ID:       cliente.ID,       //Capturando o ID do cliente
		Nome:     cliente.Nome,     //Capturando o nome do cliente
		Email:    cliente.Email,    //Capturando o email do cliente
		Telefone: cliente.Telefone, //Capturando o telefone do cliente
	}

	//Retornando o DTO de resposta
	return responseDTO, nil
}

// Função para editar um cliente
func (s *ClienteService) Atualizar(id uint, dto dtos.ClienteRequestDTO) (dtos.ClienteResponseDTO, error) {

	var cliente entities.Cliente

	//Buscando o cliente pelo ID
	err := s.repository.FindByID(&cliente, id)
	if err != nil {
		return dtos.ClienteResponseDTO{}, err
	}

	//Atualizando os dados do cliente com os dados do DTO
	cliente.Nome = dto.Nome         //Capturando o nome do cliente
	cliente.Email = dto.Email       //Capturando o email do cliente
	cliente.Telefone = dto.Telefone //Capturando o telefone do cliente

	//Salvando as alterações no banco de dados
	err = s.repository.Update(&cliente)
	if err != nil {
		return dtos.ClienteResponseDTO{}, err
	}

	//Mapeando os dados da entidade para o DTO de resposta
	responseDTO := dtos.ClienteResponseDTO{
		ID:       cliente.ID,       //Capturando o ID do cliente
		Nome:     cliente.Nome,     //Capturando o nome do cliente
		Email:    cliente.Email,    //Capturando o email do cliente
		Telefone: cliente.Telefone, //Capturando o telefone do cliente
	}

	//Retornando o DTO de resposta
	return responseDTO, nil
}

// Função para deletar um cliente
func (s *ClienteService) Excluir(id uint) (dtos.ClienteResponseDTO, error) {

	var cliente entities.Cliente

	//Buscando o cliente pelo ID
	err := s.repository.FindByID(&cliente, id)
	if err != nil {
		return dtos.ClienteResponseDTO{}, err
	}

	//Deletando o cliente do banco de dados
	err = s.repository.Delete(&cliente)

	//Mapeando os dados da entidade para o DTO de resposta
	responseDTO := dtos.ClienteResponseDTO{
		ID:       cliente.ID,       //Capturando o ID do cliente
		Nome:     cliente.Nome,     //Capturando o nome do cliente
		Email:    cliente.Email,    //Capturando o email do cliente
		Telefone: cliente.Telefone, //Capturando o telefone do cliente
	}

	//Retornando o DTO de resposta
	return responseDTO, nil
}

// Função para listar todos os clientes
func (s *ClienteService) ListarTodos() ([]dtos.ClienteResponseDTO, error) {

	var clientes []entities.Cliente

	//Buscando todos os clientes no banco de dados
	err := s.repository.FindAll(&clientes)
	if err != nil {
		return nil, err
	}

	//Mapeando os dados das entidades para os DTOs de resposta
	var responseDTOs []dtos.ClienteResponseDTO
	for _, cliente := range clientes {
		responseDTO := dtos.ClienteResponseDTO{
			ID:       cliente.ID,       //Capturando o ID do cliente
			Nome:     cliente.Nome,     //Capturando o nome do cliente
			Email:    cliente.Email,    //Capturando o email do cliente
			Telefone: cliente.Telefone, //Capturando o telefone do cliente
		}
		responseDTOs = append(responseDTOs, responseDTO)
	}

	return responseDTOs, nil
}

// Função para buscar um cliente pelo ID
func (s *ClienteService) BuscarPorID(id uint) (dtos.ClienteResponseDTO, error) {

	var cliente entities.Cliente

	//Buscando o cliente pelo ID
	err := s.repository.FindByID(&cliente, id)
	if err != nil {
		return dtos.ClienteResponseDTO{}, err
	}

	//Mapeando os dados da entidade para o DTO de resposta
	responseDTO := dtos.ClienteResponseDTO{
		ID:       cliente.ID,       //Capturando o ID do cliente
		Nome:     cliente.Nome,     //Capturando o nome do cliente
		Email:    cliente.Email,    //Capturando o email do cliente
		Telefone: cliente.Telefone, //Capturando o telefone do cliente
	}

	//Retornando o DTO de resposta
	return responseDTO, nil
}
