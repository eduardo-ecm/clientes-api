package controllers

import (
	"net/http"
	"strconv"

	"clientes-api/dtos"
	"clientes-api/services"

	_ "clientes-api/docs" //Swagger docs

	"github.com/gin-gonic/gin"
)

// Declarar a classe ClienteController
type ClienteController struct {
	service services.ClienteService
}

// Cadastrar Cliente
// @Summary Criar um novo cliente
// @Description Cadastra um novo cliente no sistema
// @Tags Clientes
// @Accept json
// @Produce json
// @Param cliente body dtos.ClienteRequestDTO true "Dados do cliente"
// @Success 201 {object} dtos.ClienteResponseDTO
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/clientes [post]
func (c *ClienteController) Post(ctx *gin.Context) {

	//Declarar uma variável do tipo ClienteRequestDTO
	var dto dtos.ClienteRequestDTO

	//Fazer o bind do corpo da requisição para o DTO
	if err := ctx.ShouldBindJSON(&dto); err != nil {
		//Retornar erro 400 - Bad Request (Dados inválidos)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return //Sair do método
	}

	//Chamar o serviço para criar o cliente
	response, err := c.service.Criar(dto)

	//Verificar se houve erro ao criar o cliente
	if err != nil {
		//Retornar erro 500 - Internal Server Error (Erro no servidor)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return //Sair do método
	}

	//Retornar o cliente criado com status 201 - Created
	ctx.JSON(http.StatusCreated, response)
}

// Atualizar Cliente
// @Summary Atualizar os dados de um cliente
// @Description Atualiza um cliente no sistema
// @Tags Clientes
// @Accept json
// @Produce json
// @Param id path int true "ID do cliente"
// @Param cliente body dtos.ClienteRequestDTO true "Dados do cliente"
// @Success 200 {object} dtos.ClienteResponseDTO
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/clientes/{id} [put]
func (c *ClienteController) Put(ctx *gin.Context) {

	//Capturar o ID enviado na URI do serviço
	idParam := ctx.Param("id")
	id, err := strconv.Atoi(idParam)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	//Declarar uma variável do tipo ClienteRequestDTO
	var dto dtos.ClienteRequestDTO

	//Fazer o bind do corpo da requisição para o DTO
	if err := ctx.ShouldBindJSON(&dto); err != nil {
		//Retornar erro 400 - Bad Request (Dados inválidos)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return //Sair do método
	}

	//Chamar o serviço para atualizar o cliente
	response, err := c.service.Atualizar(uint(id), dto)

	//Verificar se houve erro ao criar o cliente
	if err != nil {
		//Retornar erro 400 - Not Found
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Cliente não encontrado."})
		return //Sair do método
	}

	//Retornar o cliente criado com status 200 - OK
	ctx.JSON(http.StatusOK, response)
}

// Excluir Cliente
// @Summary Excluir um cliente
// @Description Exclui um cliente no sistema
// @Tags Clientes
// @Produce json
// @Param id path int true "ID do cliente"
// @Success 200 {object} dtos.ClienteResponseDTO
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/clientes/{id} [delete]
func (c *ClienteController) Delete(ctx *gin.Context) {

	//Capturar o ID enviado na URI do serviço
	idParam := ctx.Param("id")
	id, err := strconv.Atoi(idParam)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	//Chamar o serviço para excluir o cliente
	response, err := c.service.Excluir(uint(id))

	//Verificar se houve erro ao criar o cliente
	if err != nil {
		//Retornar erro 400 - Not Found
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Cliente não encontrado."})
		return //Sair do método
	}

	//Retornar o cliente criado com status 200 - OK
	ctx.JSON(http.StatusOK, response)
}

// Listar Clientes
// @Summary Listar todos os clientes
// @Description Consulta todos os clientes no sistema
// @Tags Clientes
// @Produce json
// @Success 200 {array} dtos.ClienteResponseDTO
// @Failure 500 {object} map[string]string
// @Router /api/v1/clientes [get]
func (c *ClienteController) GetAll(ctx *gin.Context) {

	//Chamar o serviço para excluir o cliente
	response, err := c.service.ListarTodos()

	//Verificar se houve erro ao criar o cliente
	if err != nil {
		//Retornar erro 500 - Internal Server Error (Erro no servidor)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return //Sair do método
	}

	//Retornar o cliente criado com status 200 - OK
	ctx.JSON(http.StatusOK, response)
}

// Obter Cliente por ID
// @Summary Obter um cliente pelo ID
// @Description Consulta um cliente no sistema pelo ID
// @Tags Clientes
// @Produce json
// @Param id path int true "ID do cliente"
// @Success 200 {object} dtos.ClienteResponseDTO
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/clientes/{id} [get]
func (c *ClienteController) GetById(ctx *gin.Context) {

	//Capturar o ID enviado na URI do serviço
	idParam := ctx.Param("id")
	id, err := strconv.Atoi(idParam)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	//Chamar o serviço para consultar o cliente
	response, err := c.service.BuscarPorID(uint(id))

	//Verificar se houve erro ao criar o cliente
	if err != nil {
		//Retornar erro 400 - Not Found
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Cliente não encontrado."})
		return //Sair do método
	}

	//Retornar o cliente criado com status 200 - OK
	ctx.JSON(http.StatusOK, response)
}