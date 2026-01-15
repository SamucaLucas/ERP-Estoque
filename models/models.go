package models

import (
	"time"
)

// Mapeia a tabela 'produtos'
type Produto struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	Nome       string    `json:"nome"`
	Descricao  string    `json:"descricao"`
	PrecoVenda float64   `json:"preco_venda"`
	SaldoAtual int       `json:"saldo_atual"`
	CustoMedio float64   `json:"custo_medio"`
	Ativo      bool      `json:"ativo"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Mapeia a tabela 'fornecedores'
type Fornecedor struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	RazaoSocial string    `json:"razao_social"`
	CNPJ        string    `json:"cnpj"`
	Email       string    `json:"email"`
	Ativo       bool      `json:"ativo"`
	CreatedAt   time.Time `json:"created_at"`
}

// Mapeia a tabela 'movimentacoes_estoque'
type MovimentacaoEstoque struct {
	ID            uint      `json:"id" gorm:"primaryKey;column:id"`
	ProdutoID     uint      `json:"produto_id"`
	Quantidade    int       `json:"quantidade"`
	Tipo          string    `json:"tipo"` // COMPRA, VENDA
	DataMovimento time.Time `json:"data_movimento"`
	Motivo        string    `json:"motivo"`
	OrigemID      uint      `json:"origem_id"`

	// Relacionamento (Para o GORM trazer os dados do produto junto se precisarmos)
	Produto Produto `json:"produto,omitempty" gorm:"foreignKey:ProdutoID"`
}

// Para garantir que o GORM use os nomes de tabela certos (plural)
func (Produto) TableName() string             { return "produtos" }
func (Fornecedor) TableName() string          { return "fornecedores" }
func (MovimentacaoEstoque) TableName() string { return "movimentacoes_estoque" }


// O Cabeçalho do Pedido
type PedidoCompra struct {
	ID           uint         `json:"id" gorm:"primaryKey"`
	FornecedorID uint         `json:"fornecedor_id"`
	Status       string       `json:"status"` // "PENDENTE", "RECEBIDO", "CANCELADO"
	ValorTotal   float64      `json:"valor_total"`
	DataEmissao  time.Time    `json:"data_emissao"`
	
	// Relacionamento: Um Pedido TEM MUITOS Itens
	Itens        []ItemCompra `json:"itens" gorm:"foreignKey:PedidoCompraID"`
}

// Os Itens do Pedido
type ItemCompra struct {
	ID             uint    `json:"id" gorm:"primaryKey"`
	PedidoCompraID uint    `json:"pedido_compra_id"`
	ProdutoID      uint    `json:"produto_id"`
	Quantidade     int     `json:"quantidade"`
	CustoUnitario  float64 `json:"custo_unitario"`
}

// Configura nomes das tabelas para o GORM achar no banco
func (PedidoCompra) TableName() string { return "pedidos_compra" }
func (ItemCompra) TableName() string { return "itens_compra" }

type DashboardResumo struct {
	TotalProdutos      int64   `json:"total_produtos"`       // Quantos itens diferentes cadastrados
	TotalItensEstoque  int64   `json:"total_itens_estoque"`  // Soma de todas as quantidades (físico)
	ValorTotalPatrimonio float64 `json:"valor_total_patrimonio"` // A soma de (Saldo * Custo Médio)
	ProdutosBaixoEstoque int64   `json:"produtos_baixo_estoque"` // Alerta de reposição
}