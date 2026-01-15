package controllers

import (
	"fmt"
	"net/http"
	"time"

	"ERP-Estoque/config"
	"ERP-Estoque/models"
	services "ERP-Estoque/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
)

// Estrutura auxiliar para receber o JSON complexo (Pedido + Lista de Itens)
type NovoPedidoInput struct {
	FornecedorID uint `json:"fornecedor_id" binding:"required"`
	Itens        []struct {
		ProdutoID     uint    `json:"produto_id" binding:"required"`
		Quantidade    int     `json:"quantidade" binding:"required"`
		CustoUnitario float64 `json:"custo_unitario" binding:"required"`
	} `json:"itens" binding:"required"`
}

// CriarPedido apenas registra a intenção de compra (Status = PENDENTE)
func CriarPedidoCompra(c *gin.Context) {
	var input NovoPedidoInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	// --- INTEGRAÇÃO: CHAMADA AO MÓDULO PYTHON ---
	// Antes de criar o pedido, verificamos se o fornecedor existe lá no outro sistema
	fornecedor, err := services.ValidarFornecedor(input.FornecedorID)
	if err != nil {
		// Se deu erro (não existe, inativo ou Python fora do ar), aborta tudo!
		c.JSON(http.StatusBadGateway, gin.H{"erro_integracao": err.Error()})
		return
	}

	// ADICIONE ESTA LINHA ABAIXO PARA "USAR" A VARIÁVEL:
	fmt.Printf("✅ Integração Sucesso: Comprando de '%s' (ID: %d)\n", fornecedor.RazaoSocial, fornecedor.ID)

	// 1. Calcular o Valor Total do Pedido
	var valorTotal float64 = 0
	var itensModel []models.ItemCompra

	for _, item := range input.Itens {
		subtotal := float64(item.Quantidade) * item.CustoUnitario
		valorTotal += subtotal

		// Prepara o objeto para salvar no banco
		itensModel = append(itensModel, models.ItemCompra{
			ProdutoID:     item.ProdutoID,
			Quantidade:    item.Quantidade,
			CustoUnitario: item.CustoUnitario,
		})
	}

	// 2. Montar o Objeto Pedido
	pedido := models.PedidoCompra{
		FornecedorID: input.FornecedorID,
		Status:       "PENDENTE", // Nasce pendente
		ValorTotal:   valorTotal,
		DataEmissao:  time.Now(),
		Itens:        itensModel, // O GORM salva os itens automaticamente
	}

	// 3. Salvar no Banco (Cria Pedido E Itens numa tacada só)
	if err := config.DB.Create(&pedido).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao criar pedido"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"mensagem":  "Pedido de compra criado (Aguardando recebimento)",
		"pedido_id": pedido.ID,
		"status":    pedido.Status,
		"total":     valorTotal,
	})
}

// ReceberPedido efetiva a entrada dos produtos no estoque
func ReceberPedido(c *gin.Context) {
	id := c.Param("id") // Pega o ID da URL (ex: /compras/1/receber)

	tx := config.DB.Begin() // Inicia a Transação

	// Em caso de erro grave, desfaz tudo
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 1. Buscar o Pedido e seus Itens
	var pedido models.PedidoCompra
	// O .Preload("Itens") é vital! Sem ele, a lista de itens vem vazia.
	if err := tx.Preload("Itens").First(&pedido, id).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"erro": "Pedido não encontrado"})
		return
	}

	// 2. Validação: Não pode receber duas vezes
	if pedido.Status != "PENDENTE" {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Este pedido já foi processado ou cancelado"})
		return
	}

	// 3. Processar cada item (O coração do Estoque)
	for _, item := range pedido.Itens {
		var produto models.Produto
		// Bloqueia a linha do produto no banco para evitar conflito (Lock)
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&produto, item.ProdutoID).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao buscar produto " + string(rune(item.ProdutoID))})
			return
		}

		// --- CÁLCULO DO CUSTO MÉDIO PONDERADO ---
		// Fórmula: ((SaldoAtual * CustoAtual) + (QtdCompra * CustoCompra)) / (SaldoAtual + QtdCompra)

		valorTotalEstoqueAtual := float64(produto.SaldoAtual) * produto.CustoMedio
		valorTotalCompraItem := float64(item.Quantidade) * item.CustoUnitario
		novoSaldo := produto.SaldoAtual + item.Quantidade

		var novoCustoMedio float64
		if novoSaldo > 0 {
			novoCustoMedio = (valorTotalEstoqueAtual + valorTotalCompraItem) / float64(novoSaldo)
		} else {
			novoCustoMedio = item.CustoUnitario // Se estava zerado/negativo, assume o preço novo
		}

		// Atualiza o Produto na Memória
		produto.SaldoAtual = novoSaldo
		produto.CustoMedio = novoCustoMedio

		// Salva Produto no Banco
		if err := tx.Save(&produto).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao atualizar produto"})
			return
		}

		// Cria Movimentação no Kardex
		movimento := models.MovimentacaoEstoque{
			ProdutoID:     produto.ID,
			Quantidade:    item.Quantidade,
			Tipo:          "COMPRA",
			Motivo:        "Recebimento Pedido #" + id,
			DataMovimento: time.Now(),
			// Aqui você poderia adicionar OrigemID se tivesse mapeado na struct
		}
		if err := tx.Create(&movimento).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao criar histórico"})
			return
		}
	}

	// 4. Atualizar Status do Pedido
	pedido.Status = "RECEBIDO"
	if err := tx.Save(&pedido).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao finalizar pedido"})
		return
	}

	// 5. Integração: Avisar Financeiro (Python)
    // Fazemos isso numa goroutine (go func) para não travar o usuário se o financeiro estiver lento
    go func() {
        services.NotificarFinanceiro(pedido.ID, pedido.FornecedorID, pedido.ValorTotal)
    }()

    // 6. Sucesso Total
    tx.Commit()
	c.JSON(http.StatusOK, gin.H{"mensagem": "Pedido recebido! Estoque atualizado.", "pedido_id": pedido.ID})
}

// CancelarRecebimento desfaz a entrada, SE houver saldo suficiente
func CancelarRecebimento(c *gin.Context) {
	id := c.Param("id")

	tx := config.DB.Begin()

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 1. Buscar o Pedido (Já Recebido)
	var pedido models.PedidoCompra
	if err := tx.Preload("Itens").First(&pedido, id).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"erro": "Pedido não encontrado"})
		return
	}

	// 2. Validação: Só pode cancelar o que está RECEBIDO
	if pedido.Status != "RECEBIDO" {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Apenas pedidos RECEBIDOS podem ser cancelados."})
		return
	}

	// 3. O Loop da Reversão
	for _, item := range pedido.Itens {
		var produto models.Produto

		// Trava o produto para leitura e escrita
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&produto, item.ProdutoID).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao buscar produto"})
			return
		}

		// --- A TRAVA DE SEGURANÇA (O Pulo do Gato) ---
		// Tentamos tirar do estoque o que entrou. Se o saldo atual for menor que isso,
		// significa que já vendemos o produto. Não podemos cancelar a compra!
		if produto.SaldoAtual < item.Quantidade {
			tx.Rollback()
			c.JSON(http.StatusConflict, gin.H{
				"erro":              "Impossível cancelar! Produtos desta compra já foram vendidos.",
				"produto_id":        produto.ID,
				"saldo_atual":       produto.SaldoAtual,
				"tentativa_estorno": item.Quantidade,
			})
			return
		}

		// 4. Atualiza Saldo (Subtrai)
		// Nota: Não vamos reverter o Custo Médio agora pois exigiria histórico complexo.
		// Vamos assumir que o custo médio atual se mantém.
		produto.SaldoAtual = produto.SaldoAtual - item.Quantidade

		if err := tx.Save(&produto).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao atualizar saldo do produto"})
			return
		}

		// 5. Gera Movimentação de Saída (Estorno)
		movimento := models.MovimentacaoEstoque{
			ProdutoID:     produto.ID,
			Quantidade:    -item.Quantidade, // Negativo
			Tipo:          "DEVOLUCAO",      // Tipo específico para estorno
			Motivo:        "Cancelamento Pedido #" + id,
			DataMovimento: time.Now(),
		}
		if err := tx.Create(&movimento).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao gerar histórico de estorno"})
			return
		}
	}

	// 6. Atualiza Status do Pedido para CANCELADO
	pedido.Status = "CANCELADO"
	if err := tx.Save(&pedido).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao atualizar status do pedido"})
		return
	}

	tx.Commit()
	c.JSON(http.StatusOK, gin.H{"mensagem": "Recebimento cancelado e estoque estornado com sucesso!"})
}
