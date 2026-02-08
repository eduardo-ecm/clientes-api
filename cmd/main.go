// @title           API de Clientes
// @version         1.0
// @description     API REST para cadastro de clientes usando Go, Gin e GORM
// @termsOfService  http://swagger.io/terms/

// @contact.name   COTI Informática
// @contact.email  contato@cotiinformatica.com.br

// @host      localhost:8081
// @BasePath  /

// @schemes http
package main

import (
	"clientes-api/config"
	"clientes-api/controllers"
	"clientes-api/entities"
	"clientes-api/middlewares"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/gin-gonic/gin"
)

// Função principal
func main() {

	//Inicia o banco de dados
	config.ConnectDatabase()

	//Migrations para que o GORM crie as tabelas no banco de dados
	config.DB.AutoMigrate(&entities.Cliente{})

	//Inicia o servidor web para rodar a API
	router := gin.Default()

	//Define as rotas da API
	controller := controllers.ClienteController{}

	//Configurar as rotas do projeto (API)
	api := router.Group("/api/v1")
	{
		clientes := api.Group("/clientes")
		clientes.Use(middlewares.AuthJWT())
		{
			clientes.POST("", controller.Post)
			clientes.PUT("/:id", controller.Put)
			clientes.DELETE("/:id", controller.Delete)
			clientes.GET("", controller.GetAll)
			clientes.GET("/:id", controller.GetById)
		}
	}	

	//Documentação do Swaggger
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	//Porta onde a API vai rodar
	router.Run(":8081")
}
