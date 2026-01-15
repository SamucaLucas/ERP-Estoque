document.addEventListener("DOMContentLoaded", function() {
    carregarDashboard();
});

async function carregarDashboard() {
    try {
        const resposta = await fetch('/dashboard');
        const dados = await resposta.json();

        // Atualiza a tela
        formatarMoeda('valPatrimonio', dados.valor_total_patrimonio);
        document.getElementById('valEstoque').innerText = dados.total_itens_estoque;
        document.getElementById('valProdutos').innerText = dados.total_produtos;
        document.getElementById('valAlerta').innerText = dados.produtos_baixo_estoque;

    } catch (erro) {
        console.error("Erro ao buscar dashboard:", erro);
    }
}

// Função auxiliar para formatar dinheiro
function formatarMoeda(elementId, valor) {
    const formatado = valor.toLocaleString('pt-BR', { style: 'currency', currency: 'BRL' });
    document.getElementById(elementId).innerText = formatado;
}

// ... (código existente carregarDashboard)

document.addEventListener("DOMContentLoaded", function() {
    carregarDashboard();
    carregarGrafico(); // <--- CHAMA A NOVA FUNÇÃO
});

async function carregarGrafico() {
    try {
        const response = await fetch('/dashboard/grafico');
        const dados = await response.json();

        const ctx = document.getElementById('meuGraficoEstoque').getContext('2d');

        new Chart(ctx, {
            type: 'bar', // Tipo de gráfico: Barra
            data: {
                labels: dados.labels, // Ex: ["COMPRA", "DEVOLUCAO"]
                datasets: [{
                    label: 'Quantidade de Operações',
                    data: dados.values, // Ex: [10, 2]
                    backgroundColor: [
                        'rgba(54, 162, 235, 0.6)', // Azul para o primeiro
                        'rgba(255, 99, 132, 0.6)', // Vermelho para o segundo
                        'rgba(75, 192, 192, 0.6)' // Verde
                    ],
                    borderColor: [
                        'rgba(54, 162, 235, 1)',
                        'rgba(255, 99, 132, 1)',
                        'rgba(75, 192, 192, 1)'
                    ],
                    borderWidth: 1
                }]
            },
            options: {
                responsive: true,
                maintainAspectRatio: false,
                scales: {
                    y: { beginAtZero: true }
                }
            }
        });

    } catch (erro) {
        console.error("Erro ao carregar gráfico:", erro);
    }
}