# Go Expert Auction Labs

Projeto de leilão em tempo real utilizando Go, WebSockets e MongoDB.

## 📋 Pré-requisitos

- Go 1.20+
- Docker e Docker Compose

## 🚀 Como Rodar o Projeto

### 1. Subir a infraestrutura (MongoDB)

Utilize o docker-compose para subir o banco de dados necessário:

    docker-compose up -d

### 2. Configurar Variáveis de Ambiente

Crie um arquivo `.env` na raiz do projeto. A variável `AUCTION_DURATION` é essencial para testar o fechamento automático.

Exemplo de configuração (`.env`):

    MONGO_URL=mongodb://admin:admin@localhost:27017/auctions?authSource=admin
    MONGO_DB=auctions
    PORT=8080
    AUCTION_DURATION=30

*Nota: `AUCTION_DURATION` define o tempo em segundos para o leilão fechar automaticamente.*

### 3. Executar a aplicação

Com o banco rodando e as variáveis configuradas:

    go run cmd/auction/main.go

---

## 🧪 Testando o Fechamento Automático

O desafio implementou uma rotina que fecha o leilão automaticamente após o tempo definido.

### Opção A: Teste Automatizado (Recomendado)

Foi criado um teste de integração (`create_auction_test.go`) que cria um leilão, aguarda o tempo definido e valida o status `Completed` no banco.

1. Garanta que o Docker esteja rodando.
2. Execute o comando:

    go test -v internal/infra/database/auction/create_auction_test.go

### Opção B: Teste Manual via cURL

1. Inicie a aplicação (`go run cmd/auction/main.go`).
2. Crie um novo leilão:

    curl -X POST http://localhost:8080/auction \
      -H "Content-Type: application/json" \
      -d '{
        "product_name": "Playstation 5",
        "category": "Electronics",
        "description": "Console novo",
        "condition": 0
      }'

3. Verifique os logs da aplicação. Após o tempo configurado (ex: 30s), você verá:
   > "Auction {ID} closed automatically after 30s"

4. O status no banco de dados será atualizado de `0` (Active) para `1` (Completed).