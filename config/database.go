package config

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	// Lê as configurações do arquivo .env
	host := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")

	// Previne erro bobo: Se o .env estiver vazio, define um padrão para não quebrar
	if host == "" {
		host = "localhost"
	}
	if user == "" {
		user = "postgres"
	}
	if port == "" {
		port = "5432"
	}

	// Monta a string de conexão segura
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable", host, user, password, dbname, port)

	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal("❌ Falha ao conectar no banco de dados: ", err)
	}

	DB = database
	fmt.Println("✅ Banco de Dados conectado com sucesso!")
}
