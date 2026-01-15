package routers

import (
	"ERP-Estoque/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// 1. Configurações de Front-end (Estáticos e Templates)
	// O main.go vai carregar os templates, mas os estáticos definimos aqui
	r.Static("/static", "./static")

	// 2. Rotas de Visualização (HTML)
	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "dashboard.html", nil)
	})

	r.GET("/produtos-view", func(c *gin.Context) {
		c.HTML(200, "produtos.html", nil)
	})

	r.GET("/compras-view", func(c *gin.Context) {
		c.HTML(200, "compras.html", nil)
	})
    r.GET("/movimentacoes-view", func(c *gin.Context) {
        c.HTML(200, "movimentacoes.html", nil)
    })
	// 3. API - Produtos

	r.GET("/produtos", controllers.ListarProdutos)
	r.POST("/produtos", controllers.CriarProduto)

	r.GET("/produtos/:id", controllers.ObterProduto)   // Para preencher o modal
	r.PUT("/produtos/:id", controllers.AtualizarProduto) // Para salvar

	// Grupo de Produtos
	r.GET("/api/produtos", func(c *gin.Context) {
		// Chame seu controller aqui
	})

	// 4. API - Dashboard
	r.GET("/dashboard", controllers.GetDashboardResumo)
	r.GET("/dashboard/grafico", controllers.GetDadosGrafico)

	// 5. API - Estoque e Movimentações
	r.POST("/movimentacoes", controllers.MovimentarEstoque)
	r.GET("/produtos/:id/historico", controllers.ConsultarHistorico)
    // Rota da API de Dados
    r.GET("/movimentacoes-geral", controllers.ListarTodasMovimentacoes)

	// 6. API - Compras
	r.POST("/compras", controllers.CriarPedidoCompra)
	r.POST("/compras/:id/receber", controllers.ReceberPedido)
	r.POST("/compras/:id/cancelar", controllers.CancelarRecebimento)
}
