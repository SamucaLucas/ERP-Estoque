package controllers

import (
	"net/http"
	"time"

	"ERP-Estoque/config"
	"ERP-Estoque/models"

	"github.com/gin-gonic/gin"
)

// Estrutura para receber o JSON do usuário (Input)
// Note que validamos se os campos são obrigatórios (binding:"required")
type MovimentacaoInput struct {
	ProdutoID  uint   `json:"produto_id" binding:"required"`
	Quantidade int    `json:"quantidade" binding:"required"` // Ex: 10 (entrada) ou -5 (saída)
	Tipo       string `json:"tipo" binding:"required"`       // "COMPRA", "VENDA"
	Motivo     string `json:"motivo"`
}

func MovimentarEstoque(c *gin.Context) {
	var input MovimentacaoInput

	// 1. Validar se o JSON enviado está correto
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Dados inválidos: " + err.Error()})
		return
	}

	// 2. INICIAR TRANSAÇÃO (O Segredo do ERP)
	// Tudo que acontecer a partir de agora é "tudo ou nada"
	tx := config.DB.Begin()

	// Se der pânico (erro grave) no código, faz rollback automático
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 3. Buscar o Produto e travar a linha (Lock) para evitar concorrência
	var produto models.Produto
	if err := tx.First(&produto, input.ProdutoID).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"erro": "Produto não encontrado"})
		return
	}

	// 4. Regra de Negócio: Bloquear saldo negativo na SAÍDA
	novoSaldo := produto.SaldoAtual + input.Quantidade
	if novoSaldo < 0 {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{
			"erro":        "Saldo insuficiente",
			"saldo_atual": produto.SaldoAtual,
			"tentativa":   input.Quantidade, // Vai ser negativo
		})
		return
	}

	// 5. Atualizar o Saldo do Produto
	produto.SaldoAtual = novoSaldo
	if err := tx.Save(&produto).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao atualizar saldo"})
		return
	}

	// 6. Criar o Histórico (Kardex)
	movimentacao := models.MovimentacaoEstoque{
		ProdutoID:     input.ProdutoID,
		Quantidade:    input.Quantidade,
		Tipo:          input.Tipo,
		Motivo:        input.Motivo,
		DataMovimento: time.Now(),
	}

	if err := tx.Create(&movimentacao).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao salvar histórico"})
		return
	}

	// 7. SUCESSO! Efetivar tudo no banco.
	tx.Commit()

	c.JSON(http.StatusCreated, gin.H{
		"mensagem":     "Estoque movimentado com sucesso!",
		"novo_saldo":   novoSaldo,
		"movimento_id": movimentacao.ID,
	})
}

func ConsultarHistorico(c *gin.Context) {
	// Pega o ID que vem na URL (ex: /produtos/1/historico)
	produtoID := c.Param("id")

	var historico []models.MovimentacaoEstoque

	// Busca no banco: WHERE produto_id = ? ORDER BY data_movimento DESC
	result := config.DB.Where("produto_id = ?", produtoID).Order("data_movimento desc").Find(&historico)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao buscar histórico"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"produto_id": produtoID,
		"total_movimentacoes": result.RowsAffected,
		"historico": historico,
	})
}

// ListarProdutos busca todos os produtos no banco para preencher a tabela
func ListarProdutos(c *gin.Context) {
	var produtos []models.Produto

	// Busca todos os registros (SELECT * FROM produtos)
	// Adicionamos Order("id asc") para a lista não ficar bagunçada
	if err := config.DB.Order("id asc").Find(&produtos).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao buscar produtos"})
		return
	}

	c.JSON(http.StatusOK, produtos)
}

// CriarProduto recebe um JSON e salva um novo cadastro
func CriarProduto(c *gin.Context) {
	var produto models.Produto

	// 1. Tenta ler o JSON enviado pelo Front-end
	if err := c.ShouldBindJSON(&produto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	// 2. Regra: Produto novo nasce com estoque zerado
	// (Para ter estoque, o usuário deve fazer uma "Compra" ou "Ajuste" depois)
	produto.SaldoAtual = 0
	produto.CustoMedio = 0
	produto.Ativo = true

	// 3. Salva no Banco
	if err := config.DB.Create(&produto).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao criar produto no banco"})
		return
	}

	c.JSON(http.StatusCreated, produto)
}

// ObterProduto busca um único produto pelo ID
func ObterProduto(c *gin.Context) {
	id := c.Param("id")
	var produto models.Produto

	if err := config.DB.First(&produto, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Produto não encontrado"})
		return
	}

	c.JSON(http.StatusOK, produto)
}

// AtualizarProduto recebe os dados novos e salva
func AtualizarProduto(c *gin.Context) {
	id := c.Param("id")
	var produto models.Produto

	// 1. Verifica se existe
	if err := config.DB.First(&produto, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Produto não encontrado"})
		return
	}

	// 2. Lê o JSON enviado (apenas os campos que queremos permitir alterar)
	// Criamos uma struct anônima aqui para garantir que ninguém mande "saldo_atual" via JSON
	var input struct {
		Nome       string  `json:"nome"`
		Descricao  string  `json:"descricao"`
		PrecoVenda float64 `json:"preco_venda"`
		Ativo      bool    `json:"ativo"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	// 3. Atualiza os campos
	produto.Nome = input.Nome
	produto.Descricao = input.Descricao
	produto.PrecoVenda = input.PrecoVenda
	produto.Ativo = input.Ativo

	config.DB.Save(&produto)

	c.JSON(http.StatusOK, produto)
}

// ListarTodasMovimentacoes busca as ultimas 50 movimentações de QUALQUER produto
func ListarTodasMovimentacoes(c *gin.Context) {
	var movs []models.MovimentacaoEstoque
    
    // Preload("Produto") é vital para mostrar o NOME do produto, não só o ID
	if err := config.DB.Preload("Produto").Order("data_movimento desc").Limit(50).Find(&movs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro ao buscar dados"})
		return
	}

	c.JSON(http.StatusOK, movs)
}