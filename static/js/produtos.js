document.addEventListener("DOMContentLoaded", function() {
    carregarProdutos();
});

async function carregarProdutos() {
    try {
        const response = await fetch('/produtos');

        // Verifica se a resposta foi sucesso (200)
        if (!response.ok) {
            throw new Error(`Erro HTTP: ${response.status}`);
        }

        const produtos = await response.json();

        const tbody = document.getElementById('tabela-corpo');
        tbody.innerHTML = '';

        // Se a lista estiver vazia
        if (produtos.length === 0) {
            tbody.innerHTML = '<tr><td colspan="7" class="text-center">Nenhum produto cadastrado.</td></tr>';
            return;
        }

        produtos.forEach(prod => {
            // CORREÇÃO AQUI: O Go manda "saldo_atual", não "quantidade"
            let qtd = prod.saldo_atual;

            // Lógica visual
            let classeSaldo = qtd < 10 ? 'badge-estoque-baixo' : 'badge-estoque-ok';

            // CORREÇÃO AQUI: O Go manda "custo_medio", não "custo_unitario"
            let custo = prod.custo_medio ? prod.custo_medio.toLocaleString('pt-BR', { style: 'currency', currency: 'BRL' }) : 'R$ 0,00';

            // CORREÇÃO AQUI: O Go manda "preco_venda"
            let preco = prod.preco_venda ? prod.preco_venda.toLocaleString('pt-BR', { style: 'currency', currency: 'BRL' }) : 'R$ 0,00';

            const tr = `
                <tr>
                    <td>#${prod.id}</td>
                    <td>
                        <strong>${prod.nome}</strong><br>
                        <small class="text-muted">${prod.descricao || ''}</small>
                    </td>
                    <td>
                        <span class="badge ${classeSaldo} p-2">
                            ${qtd} unid.
                        </span>
                    </td>
                    <td>${custo}</td>
                    <td>${preco}</td>
                    <td>
                        ${prod.ativo ? '<span class="badge bg-success">Ativo</span>' : '<span class="badge bg-secondary">Inativo</span>'}
                    </td>
                    <td>
                        <button class="btn btn-sm btn-outline-primary" onclick="abrirModalEditar(${prod.id})"><i class="fas fa-edit"></i></button>
                        <button class="btn btn-sm btn-outline-info" onclick="verHistorico(${prod.id})"><i class="fas fa-history"></i></button>
                    </td>
                </tr>
            `;
            tbody.innerHTML += tr;
        });

    } catch (error) {
        console.error("Erro detalhado:", error);
        document.getElementById('tabela-corpo').innerHTML = `<tr><td colspan="7" class="text-danger text-center">Erro ao carregar: ${error.message}</td></tr>`;
    }
}

function verHistorico(id) {
    alert("Funcionalidade de Histórico para ID " + id + " em breve!");
}



async function salvarProduto() {
    // 1. Pega os valores dos inputs
    const nome = document.getElementById('nome').value;
    const descricao = document.getElementById('descricao').value;
    const precoVenda = document.getElementById('preco_venda').value;

    if (!nome || !precoVenda) {
        alert("Preencha os campos obrigatórios!");
        return;
    }

    // 2. Monta o objeto JSON (igual ao struct do Go)
    const payload = {
        nome: nome,
        descricao: descricao,
        preco_venda: parseFloat(precoVenda)
    };

    try {
        // 3. Envia para o Back-end
        const response = await fetch('/produtos', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload)
        });

        if (!response.ok) throw new Error('Erro ao salvar');

        // 4. Sucesso!
        alert("Produto cadastrado com sucesso!");

        // Fecha o modal (usando Bootstrap JS)
        const modal = bootstrap.Modal.getInstance(document.getElementById('modalNovoProduto'));
        modal.hide();

        // Limpa o formulário e recarrega a tabela
        document.getElementById('formProduto').reset();
        carregarProdutos();

    } catch (error) {
        console.error(error);
        alert("Erro ao salvar produto.");
    }
}

// ... (código anterior)

async function verHistorico(id) {
    try {
        // 1. Chama a API do Go que criamos lá no começo
        const response = await fetch(`/produtos/${id}/historico`);
        const dados = await response.json();

        // 2. Limpa e prepara a tabela
        const tbody = document.getElementById('tabelaHistorico');
        tbody.innerHTML = '';

        document.getElementById('histTituloProduto').innerText = `Movimentações do Produto ID #${dados.produto_id}`;

        if (dados.historico.length === 0) {
            tbody.innerHTML = '<tr><td colspan="4" class="text-center">Nenhuma movimentação registrada.</td></tr>';
        } else {
            // 3. Preenche as linhas
            dados.historico.forEach(mov => {
                // Formata data (ex: 11/01/2026 15:30)
                const dataFormatada = new Date(mov.data_movimento).toLocaleString('pt-BR');

                // Define cor: Entrada (Verde), Saída (Vermelho)
                const corBadge = mov.quantidade > 0 ? 'bg-success' : 'bg-danger';
                const sinal = mov.quantidade > 0 ? '+' : ''; // Adiciona o + se for positivo

                const tr = `
                    <tr>
                        <td>${dataFormatada}</td>
                        <td><span class="badge ${corBadge}">${mov.tipo}</span></td>
                        <td class="fw-bold">${sinal}${mov.quantidade}</td>
                        <td>${mov.motivo || '-'}</td>
                    </tr>
                `;
                tbody.innerHTML += tr;
            });
        }

        // 4. Abre o Modal
        const modal = new bootstrap.Modal(document.getElementById('modalHistorico'));
        modal.show();

    } catch (error) {
        console.error(error);
        alert("Erro ao carregar histórico.");
    }
}

// ... (código anterior)

// Abre o modal e preenche os dados atuais
async function abrirModalEditar(id) {
    try {
        const res = await fetch(`/produtos/${id}`);
        if (!res.ok) throw new Error("Erro ao buscar produto");

        const prod = await res.json();

        // Preenche os campos do formulário
        document.getElementById('edit_id').value = prod.id;
        document.getElementById('edit_nome').value = prod.nome;
        document.getElementById('edit_descricao').value = prod.descricao;
        document.getElementById('edit_preco').value = prod.preco_venda;
        document.getElementById('edit_ativo').checked = prod.ativo;

        // Abre o modal
        const modal = new bootstrap.Modal(document.getElementById('modalEditarProduto'));
        modal.show();

    } catch (error) {
        alert("Erro ao carregar dados para edição.");
        console.error(error);
    }
}

// Envia os dados alterados para o Go
async function salvarEdicao() {
    const id = document.getElementById('edit_id').value;
    const nome = document.getElementById('edit_nome').value;
    const preco = document.getElementById('edit_preco').value;
    const ativo = document.getElementById('edit_ativo').checked;

    if (!nome || !preco) {
        alert("Preencha os campos obrigatórios.");
        return;
    }

    const payload = {
        nome: nome,
        descricao: document.getElementById('edit_descricao').value,
        preco_venda: parseFloat(preco),
        ativo: ativo
    };

    try {
        const res = await fetch(`/produtos/${id}`, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload)
        });

        if (!res.ok) throw new Error("Erro ao atualizar");

        alert("Produto atualizado com sucesso!");

        // Fecha modal e recarrega
        // Nota: Como criamos uma nova instância do modal ao abrir, precisamos esconder o elemento DOM direto
        // ou recarregar a página. O reload é mais garantido aqui.
        window.location.reload();

    } catch (error) {
        alert("Erro ao salvar alterações.");
        console.error(error);
    }
}