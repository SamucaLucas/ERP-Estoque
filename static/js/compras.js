let carrinho = [];

document.addEventListener("DOMContentLoaded", function() {
    carregarSelectProdutos();
});

// 1. Busca produtos para preencher o Dropdown
async function carregarSelectProdutos() {
    try {
        const res = await fetch('/produtos');
        const produtos = await res.json();

        const select = document.getElementById('selectProduto');
        select.innerHTML = '<option value="">Selecione um produto...</option>';

        produtos.forEach(p => {
            // Guarda o nome no atributo data-nome para usar depois
            const option = document.createElement('option');
            option.value = p.id;
            option.text = `#${p.id} - ${p.nome}`;
            option.setAttribute('data-nome', p.nome);
            select.appendChild(option);
        });
    } catch (err) {
        console.error("Erro ao carregar produtos", err);
    }
}

// 2. Adiciona item na tabela visual (Carrinho)
function adicionarAoCarrinho() {
    const select = document.getElementById('selectProduto');
    const idProduto = select.value;
    const nomeProduto = select.options[select.selectedIndex].getAttribute('data-nome');
    const qtd = parseInt(document.getElementById('qtd').value);
    const custo = parseFloat(document.getElementById('custo').value);

    if (!idProduto || !qtd || !custo) {
        alert("Preencha todos os campos do item!");
        return;
    }

    // Adiciona no Array
    carrinho.push({
        produto_id: parseInt(idProduto),
        nome: nomeProduto,
        quantidade: qtd,
        custo_unitario: custo
    });

    atualizarTabela();
}

// 3. Renderiza a tabela HTML
function atualizarTabela() {
    const tbody = document.getElementById('tabelaItens');
    tbody.innerHTML = '';
    let totalGeral = 0;

    carrinho.forEach((item, index) => {
        const subtotal = item.quantidade * item.custo_unitario;
        totalGeral += subtotal;

        tbody.innerHTML += `
            <tr>
                <td>${item.nome}</td>
                <td>${item.quantidade}</td>
                <td>${item.custo_unitario.toLocaleString('pt-BR', {style:'currency', currency:'BRL'})}</td>
                <td>${subtotal.toLocaleString('pt-BR', {style:'currency', currency:'BRL'})}</td>
                <td><button class="btn btn-sm btn-danger" onclick="removerItem(${index})"><i class="fas fa-trash"></i></button></td>
            </tr>
        `;
    });

    document.getElementById('totalPedido').innerText = totalGeral.toLocaleString('pt-BR', { style: 'currency', currency: 'BRL' });
}

function removerItem(index) {
    carrinho.splice(index, 1);
    atualizarTabela();
}

// 4. Envia tudo para o Go
async function finalizarCompra() {
    if (carrinho.length === 0) {
        alert("O carrinho está vazio!");
        return;
    }

    const fornecedorId = document.getElementById('fornecedor_id').value;

    // Monta o JSON igual o Go espera (NovoPedidoInput)
    const payload = {
        fornecedor_id: parseInt(fornecedorId),
        itens: carrinho.map(item => ({
            produto_id: item.produto_id,
            quantidade: item.quantidade,
            custo_unitario: item.custo_unitario
        }))
    };

    try {
        const res = await fetch('/compras', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload)
        });

        const json = await res.json();

        if (!res.ok) throw new Error(json.erro || json.erro_integracao || "Erro desconhecido");

        // SUCESSO!
        // Agora vem o pulo do gato: O pedido foi CRIADO, mas ainda está PENDENTE.
        // Vamos perguntar se o usuário quer RECEBER agora.
        if (confirm(`Pedido #${json.pedido_id} criado com sucesso!\n\nDeseja confirmar o recebimento e atualizar o estoque agora?`)) {
            await receberPedido(json.pedido_id);
        } else {
            alert("Pedido salvo como Pendente.");
            window.location.reload();
        }

    } catch (err) {
        alert("Erro: " + err.message);
    }
}

async function receberPedido(id) {
    try {
        const res = await fetch(`/compras/${id}/receber`, { method: 'POST' });
        const json = await res.json();

        if (!res.ok) throw new Error(json.erro);

        alert("Sucesso! Estoque atualizado.");
        window.location.href = "/produtos-view"; // Volta para ver o saldo
    } catch (err) {
        alert("Erro ao receber: " + err.message);
    }
}