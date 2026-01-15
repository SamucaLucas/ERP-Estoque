package config

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	// 1. Configuração da String de Conexão (DSN)
	// Note que tirei o 'search_path=estoque' e mudei o dbname para ERP_Estoque
	dsn := "host=localhost user=samucael password=2784 dbname=ERP_Estoque port=5432 sslmode=disable TimeZone=America/Sao_Paulo"

	var err error

	// 2. Conectando (Sem configuração de prefixo de tabela, vai usar o padrão 'public')
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal("❌ Erro: Não foi possível conectar ao banco ERP_Estoque. Verifique se ele existe e se a senha está certa.\nErro:", err)
	}

	fmt.Println("✅ Conectado ao banco ERP_Estoque com sucesso!")
}
