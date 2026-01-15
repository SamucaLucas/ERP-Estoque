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
	FornecedorID uint    `json:"fornecedor_id"`
	Valor        float64 `json:"valor"`
	Descricao    string  `json:"descricao"`     // Ex: "Compra Pedido #12"
	DataVencimento string `json:"data_vencimento"` // Ex: "2026-02-11"
}

// NotificarFinanceiro avisa o Python que uma compra foi recebida
func NotificarFinanceiro(pedidoID uint, fornecedorID uint, valorTotal float64) error {
	baseURL := os.Getenv("API_FINANCEIRO_URL")
	if baseURL == "" {
		// Se não tiver configurado, apenas loga e ignora (para não travar seu teste)
		fmt.Println("⚠️ Aviso: API Financeiro não configurada. Conta a pagar não gerada.")
		return nil
	}

	// Monta o JSON para o Financeiro
	payload := ContaPagarDTO{
		FornecedorID: fornecedorID,
		Valor:        valorTotal,
		Descricao:    fmt.Sprintf("Pedido de Compra Estoque #%d", pedidoID),
		DataVencimento: time.Now().AddDate(0, 1, 0).Format("2006-01-02"), // Vence em 30 dias (exemplo)
	}

	jsonBody, _ := json.Marshal(payload)

	// Envia (Post)
	resp, err := http.Post(fmt.Sprintf("%s/api/contas-pagar", baseURL), "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("erro ao conectar no financeiro: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 201 && resp.StatusCode != 200 {
		return fmt.Errorf("financeiro rejeitou a conta (Status %d)", resp.StatusCode)
	}

	fmt.Println("✅ Financeiro notificado: Conta a pagar criada!")
	return nil
}