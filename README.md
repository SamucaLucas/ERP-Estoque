# 📦 Módulo de Estoque & Compras - ERP

> Módulo de alto desempenho para gestão de estoque, controle de custos e entradas de notas fiscais, desenvolvido como parte de um sistema ERP distribuído.

![Go Version](https://img.shields.io/badge/Go-1.20+-00ADD8?style=flat&logo=go)
![Gin Framework](https://img.shields.io/badge/Gin-Framework-00ADD8?style=flat&logo=go)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15-316192?style=flat&logo=postgresql)
![Bootstrap](https://img.shields.io/badge/Front--End-Bootstrap%205-7952B3?style=flat&logo=bootstrap)

## 🎯 Sobre o Projeto
Este sistema é o coração logístico de um ERP acadêmico. Ele é responsável por gerenciar todo o ciclo de vida dos produtos, desde o cadastro e recebimento (Compra) até a auditoria de movimentações (Kardex).

O sistema foi projetado seguindo uma arquitetura de **Microsserviços**, comunicando-se via API REST com outros módulos desenvolvidos em Python (Financeiro e Cadastros).

### ✨ Principais Funcionalidades
* **Dashboard Gerencial:** KPIs em tempo real (Patrimônio, Curva ABC, Alertas de Estoque) e gráficos de movimentação.
* **Gestão de Produtos:** CRUD completo com controle de status e precificação.
* **Entrada de Mercadoria (Compras):**
    * Validação automática de Fornecedor (via integração com módulo externo).
    * Cálculo automático de totais.
    * Atualização transacional de saldo (ACID).
* **Kardex (Auditoria):** Histórico imutável de todas as entradas e saídas por produto.
* **Integrações:**
    * 📡 **Recebe** requisições de Venda (Baixa de estoque).
    * 📡 **Consulta** APIs de Cadastro (Validação de Fornecedor).
    * 📡 **Notifica** API Financeira (Geração de Contas a Pagar).

---

## 🛠️ Tecnologias Utilizadas

* **Back-end:** Golang (Linguagem), Gin Gonic (Web Framework).
* **Banco de Dados:** PostgreSQL, GORM (ORM).
* **Front-end:** HTML5, CSS3, JavaScript (Vanilla), Bootstrap 5, Chart.js.
* **Utilitários:** Godotenv (Variáveis de ambiente).

---

## 📸 Screenshots

*(Espaço reservado para você colocar os prints do Dashboard, Tela de Produtos e Tela de Compras)*

---

## 🚀 Como Rodar o Projeto

### Pré-requisitos
* **Go** (Golang) instalado.
* **PostgreSQL** rodando localmente.

### Passo 1: Clone o Repositório
```bash
git clone [https://github.com/SEU-USUARIO/sistema-estoque.git](https://github.com/SEU-USUARIO/sistema-estoque.git)
cd sistema-estoque

```

### Passo 2: Configurar o Banco de Dados

Crie um banco de dados vazio no seu PostgreSQL:

```sql
CREATE DATABASE ERP_Estoque;

```

### Passo 3: Configurar Variáveis de Ambiente

Crie um arquivo `.env` na raiz do projeto e configure suas credenciais:

```env
# Banco de Dados
DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=sua_senha
DB_NAME=ERP_Estoque
DB_PORT=5432

# Integrações (IPs dos módulos dos colegas)
API_CADASTRO_URL=http://localhost:8001
API_FINANCEIRO_URL=http://localhost:8002

```

### Passo 4: Executar

```bash
# Baixar dependências
go mod tidy

# Rodar o servidor
go run main.go

```

Acesse no navegador: `http://localhost:8080`

---

## 🔌 Documentação da API (Integração)

Este módulo expõe rotas para serem consumidas pelo **Time de Vendas**:

| Método | Rota | Descrição |
| --- | --- | --- |
| `GET` | `/produtos` | Lista todos os produtos e seus saldos atuais. |
| `GET` | `/produtos/:id` | Busca detalhes de um produto específico (Preço/Saldo). |
| `POST` | `/movimentacoes` | Registra uma saída (Venda). Enviar quantidade negativa. |

### Exemplo de Payload (Baixa de Estoque)

```json
{
  "produto_id": 1,
  "quantidade": -5,
  "tipo": "VENDA",
  "motivo": "Venda PDV #1023"
}

```

---

## 📝 Estrutura do Projeto

O código segue uma arquitetura limpa e modular:

```text
/sistema-estoque
|-- /config       # Conexão com Banco de Dados
|-- /controllers  # Lógica de controle (Handlers HTTP)
|-- /models       # Estruturas de dados (Structs do GORM)
|-- /routers      # Definição das rotas da API
|-- /services     # Regras de negócio e Integrações externas
|-- /static       # CSS, JS e Imagens
|-- /templates    # Arquivos HTML
|-- main.go       # Ponto de entrada

```

---

### Desenvolvido por

**Samuel Lucas** - *Módulo de Estoque (Golang)*
