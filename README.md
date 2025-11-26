# Go Auctions - Sistema de Leilões com Fechamento Automático

Este projeto implementa um sistema de leilões em Go com funcionalidade de fechamento automático baseado em tempo configurável.

## Funcionalidades

- ✅ Criação de leilões
- ✅ Sistema de lances (bids)
- ✅ **Fechamento automático de leilões** (Nova funcionalidade)
- ✅ Validação de leilões ativos/fechados
- ✅ Concorrência segura com goroutines e mutexes
- ✅ Configuração via variáveis de ambiente

## Nova Funcionalidade: Fechamento Automático

### Implementação

A funcionalidade de fechamento automático foi implementada no arquivo `internal/infra/database/auction/create_auction.go` e inclui:

1. **Cálculo do tempo de expiração**: Baseado na variável de ambiente `AUCTION_INTERVAL`
2. **Goroutine de monitoramento**: Cada leilão criado inicia uma goroutine que monitora seu tempo de vida
3. **Atualização automática**: Quando o tempo expira, o status do leilão é automaticamente alterado para `Completed`
4. **Segurança de concorrência**: Uso de mutexes para operações thread-safe

### Componentes Implementados

- `scheduleAuctionClosure()`: Agenda o fechamento automático do leilão
- `closeExpiredAuction()`: Executa o fechamento do leilão expirado
- `UpdateAuction()`: Atualiza o status do leilão no banco de dados
- `getAuctionInterval()`: Obtém o intervalo de tempo das variáveis de ambiente

## Configuração do Ambiente

### Variáveis de Ambiente

Edite o arquivo `cmd/auction/.env`:

```env
BATCH_INSERT_INTERVAL=20s
MAX_BATCH_SIZE=4
AUCTION_INTERVAL=20s              # Tempo de duração do leilão

MONGO_INITDB_ROOT_USERNAME: admin
MONGO_INITDB_ROOT_PASSWORD: admin
MONGODB_URL=mongodb://admin:admin@mongodb:27017/auctions?authSource=admin
MONGODB_DB=auctions
```

### Configuração do Tempo de Leilão

A variável `AUCTION_INTERVAL` define por quanto tempo um leilão permanece ativo:

- Formato: `20s` (20 segundos), `5m` (5 minutos), `1h` (1 hora)
- Padrão: `5m` (5 minutos) se não configurado
- Exemplos:
  - `AUCTION_INTERVAL=30s` - Leilão dura 30 segundos
  - `AUCTION_INTERVAL=10m` - Leilão dura 10 minutos
  - `AUCTION_INTERVAL=2h` - Leilão dura 2 horas

## Como Executar

### Pré-requisitos

- Docker
- Docker Compose
- Go 1.19+ (para desenvolvimento local)

### Executando com Docker Compose

1. **Clone o repositório** (se ainda não tiver):
```bash
git clone <repository-url>
cd go-auctions
```

2. **Configure as variáveis de ambiente**:
```bash
# Edite o arquivo cmd/auction/.env conforme necessário
nano cmd/auction/.env
```

3. **Execute o projeto**:
```bash
docker-compose up --build
```

4. **Acesse a aplicação**:
- API: `http://localhost:8080`
- MongoDB: `localhost:27017`

### Executando Localmente (Desenvolvimento)

1. **Instale as dependências**:
```bash
go mod download
```

2. **Execute o MongoDB**:
```bash
docker run -d --name mongodb -p 27017:27017 -e MONGO_INITDB_ROOT_USERNAME=admin -e MONGO_INITDB_ROOT_PASSWORD=admin mongo:latest
```

3. **Configure as variáveis de ambiente**:
```bash
export AUCTION_INTERVAL=20s
export MONGODB_URL=mongodb://admin:admin@localhost:27017/auctions?authSource=admin
export MONGODB_DB=auctions
```

4. **Execute a aplicação**:
```bash
go run cmd/auction/main.go
```

## Testando a Funcionalidade

### Testes Automatizados

Execute os testes para validar o fechamento automático:

```bash
# Testes unitários
go test ./internal/infra/database/auction/... -v

# Teste específico de fechamento automático
go test ./internal/infra/database/auction/ -run TestAuctionAutomaticClosure -v
```

### Teste Manual

1. **Crie um leilão** via API:
```bash
curl -X POST http://localhost:8080/auction \
  -H "Content-Type: application/json" \
  -d '{
    "product_name": "iPhone 14",
    "category": "Electronics",
    "description": "Novo iPhone 14 em perfeito estado",
    "condition": 1
  }'
```

2. **Configure um tempo curto** (ex: `AUCTION_INTERVAL=10s`) para teste rápido

3. **Verifique o status** após o tempo configurado:
```bash
curl http://localhost:8080/auction/{auction_id}
```

4. **Observe os logs** para confirmar o fechamento automático:
```
Auction automatically closed auction_id=<id>
```

## Arquitetura da Solução

### Fluxo de Fechamento Automático

1. **Criação do Leilão**: Quando um leilão é criado, o sistema:
   - Calcula o tempo de expiração (`timestamp + AUCTION_INTERVAL`)
   - Armazena o leilão no mapa de leilões ativos
   - Inicia uma goroutine para monitorar o tempo

2. **Monitoramento**: A goroutine:
   - Usa `time.NewTimer()` para aguardar até o tempo de expiração
   - Executa de forma assíncrona sem bloquear outras operações

3. **Fechamento**: Quando o tempo expira:
   - Remove o leilão do mapa de ativos
   - Atualiza o status para `Completed` no banco de dados
   - Registra o evento nos logs

### Segurança de Concorrência

- **Mutexes**: `sync.RWMutex` para operações thread-safe no mapa de leilões ativos
- **Goroutines**: Cada leilão tem sua própria goroutine de monitoramento
- **Validação**: Verificação dupla antes de fechar leilões para evitar condições de corrida

## Estrutura do Projeto

```
internal/
├── entity/
│   └── auction_entity/
│       └── auction_entity.go          # Interface e entidades
├── infra/
│   └── database/
│       ├── auction/
│       │   ├── create_auction.go      # ✨ Implementação principal
│       │   ├── create_auction_test.go # ✨ Testes da funcionalidade
│       │   └── find_auction.go
│       └── bid/
│           └── create_bid.go          # Validação de leilões ativos
└── usecase/
    └── auction_usecase/
        └── create_auction_usecase.go
```

## Logs e Monitoramento

O sistema registra eventos importantes:

- **Criação de leilão**: Quando um novo leilão é criado
- **Fechamento automático**: `"Auction automatically closed"`
- **Erros**: Falhas na atualização do status

Para acompanhar os logs:
```bash
docker-compose logs -f app
```

## Troubleshooting

### Problemas Comuns

1. **Leilões não fecham automaticamente**:
   - Verifique a variável `AUCTION_INTERVAL`
   - Confirme que o MongoDB está acessível
   - Verifique os logs para erros

2. **Erro de conexão com MongoDB**:
   - Confirme que o MongoDB está rodando
   - Verifique as credenciais no `.env`
   - Teste a conexão: `docker-compose logs mongodb`

3. **Testes falhando**:
   - Certifique-se que o MongoDB está disponível na porta 27017
   - Execute `go mod tidy` para atualizar dependências

### Debug

Para debug detalhado, adicione logs extras:
```go
logger.Info("Scheduling auction closure", "auction_id", auctionId, "end_time", endTime)
```

## Contribuição

1. Fork o projeto
2. Crie uma branch para sua feature (`git checkout -b feature/nova-funcionalidade`)
3. Commit suas mudanças (`git commit -am 'Adiciona nova funcionalidade'`)
4. Push para a branch (`git push origin feature/nova-funcionalidade`)
5. Abra um Pull Request

## Licença

Este projeto está sob a licença MIT. Veja o arquivo `LICENSE` para mais detalhes.
