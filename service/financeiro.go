package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type ContaPagarDTO struct {
	FornecedorID   uint    `json:"fornecedor_id"`
	Valor          float64 `json:"valor"`
	Descricao      string  `json:"descricao"`       // Ex: "Compra Pedido #12"
	DataVencimento string  `json:"data_vencimento"` // Ex: "2026-02-11"
}

// NotificarFinanceiro avisa o Python que uma compra foi recebida
func NotificarFinanceiro(pedidoID uint, fornecedorID uint, valorTotal float64) error {
	// 1. CORREÇÃO: Pega a URL do FINANCEIRO, não do Cadastro
	baseURL := os.Getenv("API_FINANCEIRO_URL")

	// 2. CORREÇÃO: Se esquecer de configurar, usa a porta 8002 (padrão do financeiro)
	if baseURL == "" {
		baseURL = "http://localhost:8002"
	}

	// (Removi a linha "url := ..." que estava sobrando aqui e causava erro)

	// Monta o JSON para o Financeiro
	payload := ContaPagarDTO{
		FornecedorID:   fornecedorID,
		Valor:          valorTotal,
		Descricao:      fmt.Sprintf("Pedido de Compra Estoque #%d", pedidoID),
		DataVencimento: time.Now().AddDate(0, 1, 0).Format("2006-01-02"), // Vence em 30 dias
	}

	jsonBody, _ := json.Marshal(payload)

	// Envia (Post)
	// O Go vai concatenar: http://localhost:8002 + /api/contas-pagar
	resp, err := http.Post(fmt.Sprintf("%s/api/contas-pagar", baseURL), "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("erro ao conectar no financeiro: %v", err)
	}
	defer resp.Body.Close()

	// Aceita 200 (OK) ou 201 (Created)
	if resp.StatusCode != 201 && resp.StatusCode != 200 {
		return fmt.Errorf("financeiro rejeitou a conta (Status %d)", resp.StatusCode)
	}

	fmt.Println("✅ Financeiro notificado: Conta a pagar criada!")
	return nil
}
