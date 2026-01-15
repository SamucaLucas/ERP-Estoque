package main

import (
	"ERP-Estoque/config"
	"ERP-Estoque/models"
	"ERP-Estoque/routers"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("Aviso: Arquivo .env não encontrado. Usando variáveis de ambiente do sistema.")
	}
	
	// 1. Conecta no Banco
	config.ConnectDatabase()

	// 2. Garante as Tabelas
	config.DB.AutoMigrate(
		&models.Produto{},
		&models.Fornecedor{},
		&models.MovimentacaoEstoque{},
		&models.PedidoCompra{},
		&models.ItemCompra{},
	)

	// 3. Inicia o Gin
	r := gin.Default()

	// 4. Carrega os HTMLs (Isso precisa ser antes das rotas)
	r.LoadHTMLGlob("templates/*")

	// 5. Chama a configuração de rotas que criamos na pasta routers
	routers.SetupRoutes(r)

	// 6. Roda
	r.Run(":8080")
}
