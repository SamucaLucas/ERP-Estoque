package controllers

import (
	"net/http"

	"ERP-Estoque/config"
	"ERP-Estoque/models"

	"github.com/gin-gonic/gin"
)

func GetDashboardResumo(c *gin.Context) {
	var resumo models.DashboardResumo

	// 1. Contar quantos produtos ativos existem
	// SQL: SELECT count(*) FROM produtos WHERE ativo = true
	config.DB.Model(&models.Produto{}).Where("ativo = ?", true).Count(&resumo.TotalProdutos)

	// 2. Somar a quantidade física total (Quantos itens têm na prateleira?)
	// SQL: SELECT SUM(saldo_atual) FROM produtos WHERE ativo = true
	config.DB.Model(&models.Produto{}).
		Where("ativo = ?", true).
		Select("COALESCE(SUM(saldo_atual), 0)").
		Scan(&resumo.TotalItensEstoque)

	// 3. Calcular o Patrimônio (Ouro do ERP)
	// Multiplica Saldo * Custo de cada produto e soma tudo
	// SQL: SELECT SUM(saldo_atual * custo_medio) ...
	config.DB.Model(&models.Produto{}).
		Where("ativo = ?", true).
		Select("COALESCE(SUM(saldo_atual * custo_medio), 0)").
		Scan(&resumo.ValorTotalPatrimonio)

	// 4. Alerta: Quantos produtos tem menos de 10 unidades? (Regra simples de estoque mínimo)
	config.DB.Model(&models.Produto{}).
		Where("ativo = ? AND saldo_atual < ?", true, 10).
		Count(&resumo.ProdutosBaixoEstoque)

	c.JSON(http.StatusOK, resumo)
}

// GetDadosGrafico retorna quantas movimentações de cada tipo ocorreram
func GetDadosGrafico(c *gin.Context) {
	// Query SQL: SELECT tipo, COUNT(*) as total FROM movimentacoes_estoque GROUP BY tipo
	type Resultado struct {
		Tipo  string `json:"tipo"`
		Total int    `json:"total"`
	}

	var resultados []Resultado
	config.DB.Table("movimentacoes_estoque").Select("tipo, count(*) as total").Group("tipo").Scan(&resultados)

	// Prepara arrays para o Chart.js
	var labels []string
	var values []int

	for _, r := range resultados {
		labels = append(labels, r.Tipo)
		values = append(values, r.Total)
	}

	c.JSON(http.StatusOK, gin.H{
		"labels": labels,
		"values": values,
	})
}