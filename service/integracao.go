package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// O que esperamos receber do Python?
type FornecedorDTO struct {
	ID          uint   `json:"id"`
	RazaoSocial string `json:"razao_social"`
	Ativo       bool   `json:"ativo"`
}

// ValidarFornecedor chama a API do Python (simulada na porta 8000)
func ValidarFornecedor(id uint) (*FornecedorDTO, error) {
	// 1. Pega a URL do .env
	baseURL := os.Getenv("API_CADASTRO_URL")

	// Se esqueceu de configurar, usa o padrão local
	if baseURL == "" {
		baseURL = "http://localhost:8001"
	}

	// Monta a URL final usando a variável
	url := fmt.Sprintf("%s/api/fornecedores/%d", baseURL, id)
	// 2. Cria um cliente HTTP com Timeout (para não travar o Go se o Python cair)
	cliente := http.Client{
		Timeout: 5 * time.Second,
	}

	// 3. Faz a chamada GET
	resp, err := cliente.Get(url)
	if err != nil {
		return nil, fmt.Errorf("erro ao conectar no serviço de cadastros: %v", err)
	}
	defer resp.Body.Close()

	// 4. Analisa a resposta
	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("fornecedor não encontrado no sistema de cadastros")
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("erro no serviço de cadastros (Status: %d)", resp.StatusCode)
	}

	// 5. Traduz o JSON do Python para a Struct do Go
	var fornecedor FornecedorDTO
	if err := json.NewDecoder(resp.Body).Decode(&fornecedor); err != nil {
		return nil, fmt.Errorf("erro ao ler resposta do cadastro")
	}

	// 6. Regra de Negócio: Se existir mas estiver INATIVO, bloqueia
	if !fornecedor.Ativo {
		return nil, fmt.Errorf("o fornecedor '%s' está bloqueado/inativo", fornecedor.RazaoSocial)
	}

	return &fornecedor, nil
}
