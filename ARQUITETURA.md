# Nosso Futebol API - Documentação da Arquitetura

## 📋 Visão Geral

Este projeto é uma **API REST** desenvolvida em **Go** para fornecer dados de partidas de futebol, especificamente criada para ser consumida por uma aplicação **Galaxy Watch**. Como MVP (Minimum Viable Product), a aplicação foca na simplicidade e eficiência.

### 🎯 Objetivo
Fornecer endpoints HTTP que retornam dados de partidas de futebol em formato JSON, otimizado para consumo por dispositivos com recursos limitados como smartwatches.

---

graph TD
    subgraph Card Minimalista
        direction LR
        A("<b>FLA</b>") --- B("<b>2 x 1</b> <br> AO VIVO") --- C("<b>PAL</b>");
    end
    style B fill:#fff,stroke:#333,stroke-width:0px,color:#1DB954

## 🏗️ Arquitetura Geral

O projeto segue o padrão **Clean Architecture** (Arquitetura Limpa) com **Dependency Injection** (Injeção de Dependência), garantindo:
- **Separação de responsabilidades**
- **Facilidade de testes**
- **Baixo acoplamento**
- **Alta coesão**

### 📂 Estrutura de Diretórios

```
nosso-futebol-api/
├── cmd/api/                    # Camada de Entrada da Aplicação
│   └── main.go                # Ponto de entrada, configuração e inicialização
├── internal/                   # Código privado da aplicação
│   ├── domain/                # Camada de Domínio (regras de negócio)
│   │   └── parida.go         # Entidades e interfaces do domínio
│   ├── handler/http/          # Camada de Interface (HTTP handlers)
│   │   └── partida_handler.go # Controladores HTTP
│   └── repository/            # Camada de Infraestrutura
│       └── thesportsdb/       # Implementação concreta do repositório
│           └── thesportsdb.go # Cliente da API externa
├── go.mod                     # Gerenciamento de dependências
└── go.sum                     # Lock file das dependências
```

---

## 🧩 Camadas da Arquitetura

### 1. **Camada de Entrada** (`cmd/api/`)

**Responsabilidade**: Inicialização da aplicação e configuração de dependências.

```go
// main.go - Ponto de entrada
func main() {
    // 1. Carrega configurações de ambiente
    err := godotenv.Load()
    
    // 2. INJEÇÃO DE DEPENDÊNCIA
    dataProvider := thesportsdb.NewRepository("123")
    partidaHandler := http_handler.NewPartidaHandler(dataProvider)
    
    // 3. Configuração do servidor HTTP
    r := chi.NewRouter()
    r.Get("/v1/partidas", partidaHandler.GetPartidasDoDia)
    
    // 4. Inicialização do servidor
    http.ListenAndServe(":8080", r)
}
```

**Decisões Arquiteturais**:
- **Chi Router**: Framework web minimalista e rápido
- **godotenv**: Gerenciamento de configurações via arquivo `.env`
- **Injeção de Dependência manual**: Simples e explícita para um MVP

### 2. **Camada de Domínio** (`internal/domain/`)

**Responsabilidade**: Define as regras de negócio, entidades e contratos da aplicação.

```go
// Entidade principal
type Partida struct {
    ID       int       `json:"id"`
    Data     time.Time `json:"data"`
    Status   string    `json:"status"`
    TimeCasa string    `json:"time_casa"`
    TimeFora string    `json:"time_fora"`
    LogoCasa string    `json:"logo_casa"`
    LogoFora string    `json:"logo_fora"`
    GolsCasa int       `json:"gols_casa"`
    GolsFora int       `json:"gols_fora"`
}

// Interface que define o contrato
type FutebolDataProvider interface {
    BuscarPartidas(ctx context.Context, data time.Time, slugDaLiga string) ([]Partida, error)
}
```

**Decisões Arquiteturais**:
- **Constantes de Liga**: Identificadores agnósticos (`brasileirao-serie-a`, etc.)
- **Interface FutebolDataProvider**: Abstração que permite trocar implementações
- **Struct Partida**: Modelo otimizado para JSON, adequado para Galaxy Watch

### 3. **Camada de Interface** (`internal/handler/http/`)

**Responsabilidade**: Recebe requisições HTTP e coordena o processamento.

```go
type PartidaHandler struct {
    dataProvider domain.FutebolDataProvider // Depende da INTERFACE
}

func (h *PartidaHandler) GetPartidasDoDia(w http.ResponseWriter, r *http.Request) {
    const slugDaLiga = domain.BrasileiraoSerieB
    today := time.Now()
    
    partidas, err := h.dataProvider.BuscarPartidas(r.Context(), today, slugDaLiga)
    if err != nil {
        http.Error(w, "Falha ao buscar partidas", http.StatusInternalServerError)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(partidas)
}
```

**Decisões Arquiteturais**:
- **Dependency Injection**: Handler depende da interface, não da implementação
- **Context Propagation**: Utiliza `r.Context()` para cancelamento/timeout
- **Error Handling**: Tratamento adequado de erros com logs

### 4. **Camada de Infraestrutura** (`internal/repository/thesportsdb/`)

**Responsabilidade**: Implementa a comunicação com APIs externas.

```go
type Repository struct {
    client  *http.Client
    baseURL string
    apiKey  string
}

// Implementa domain.FutebolDataProvider
func (r *Repository) BuscarPartidas(ctx context.Context, data time.Time, slugDaLiga string) ([]domain.Partida, error) {
    // 1. Traduz slug interno para formato da API externa
    leagueName := leagueSlugToName[slugDaLiga]
    
    // 2. Constrói URL da API
    url := fmt.Sprintf("%s%s/eventsday.php?d=%s&l=%s", ...)
    
    // 3. Executa requisição HTTP
    resp, err := r.client.Do(req)
    
    // 4. Decodifica resposta JSON
    var apiResp apiResponse
    json.NewDecoder(resp.Body).Decode(&apiResp)
    
    // 5. Converte para modelo de domínio
    return paraDominio(apiResp.Events), nil
}
```

**Decisões Arquiteturais**:
- **HTTP Client configurado**: Timeout de 10 segundos
- **Mapeamento de Dados**: Tradução entre modelo da API externa e modelo interno
- **Error Handling**: Propagação adequada de erros com contexto

---

## 🔄 Fluxo de Dados

```mermaid
sequenceDiagram
    participant Client as Galaxy Watch
    participant Handler as PartidaHandler
    participant Domain as FutebolDataProvider
    participant Repo as TheSportsDB Repository
    participant API as TheSportsDB API

    Client->>Handler: GET /v1/partidas
    Handler->>Domain: BuscarPartidas(ctx, hoje, "brasileirao-serie-b")
    Domain->>Repo: BuscarPartidas(ctx, hoje, "brasileirao-serie-b")
    Repo->>Repo: Traduz slug para "Brazilian Serie B"
    Repo->>API: GET eventsday.php?d=2025-09-02&l=Brazilian%20Serie%20B
    API-->>Repo: JSON Response (eventos)
    Repo->>Repo: Converte para []domain.Partida
    Repo-->>Domain: []domain.Partida
    Domain-->>Handler: []domain.Partida
    Handler->>Handler: Serializa para JSON
    Handler-->>Client: JSON Response
```

---

## 🏛️ Padrões de Design Utilizados

### 1. **Repository Pattern**
- **Propósito**: Abstrair o acesso a dados
- **Implementação**: Interface `FutebolDataProvider` com implementação `thesportsdb.Repository`
- **Benefício**: Facilita trocas de APIs externas no futuro

### 2. **Dependency Injection**
- **Propósito**: Inverter dependências e facilitar testes
- **Implementação**: Manual no `main.go`
- **Benefício**: Baixo acoplamento entre camadas

### 3. **Clean Architecture**
- **Propósito**: Separar responsabilidades em camadas bem definidas
- **Implementação**: Domínio → Interface → Infraestrutura
- **Benefício**: Código testável e manutenível

### 4. **Data Transfer Object (DTO)**
- **Propósito**: Transferir dados entre camadas
- **Implementação**: Struct `domain.Partida` otimizada para JSON
- **Benefício**: Controle total sobre a API pública

---

## 📊 Arquitetura Visual

```mermaid
graph TB
    subgraph "Camada de Entrada"
        MAIN[main.go]
    end
    
    subgraph "Camada de Interface"
        HANDLER[PartidaHandler]
    end
    
    subgraph "Camada de Domínio"
        ENTITY[Partida]
        INTERFACE[FutebolDataProvider]
    end
    
    subgraph "Camada de Infraestrutura"
        REPO[TheSportsDB Repository]
    end
    
    subgraph "APIs Externas"
        EXTERNAL[TheSportsDB API]
    end
    
    MAIN --> HANDLER
    MAIN --> REPO
    HANDLER --> INTERFACE
    REPO -.-> INTERFACE
    REPO --> EXTERNAL
    HANDLER --> ENTITY
    REPO --> ENTITY
```

---

## ⚡ Características Específicas do Go

### 1. **Interfaces Implícitas**
Em Go, não é necessário declarar explicitamente que um tipo implementa uma interface:

```go
// thesportsdb.Repository implementa automaticamente domain.FutebolDataProvider
// apenas por ter o método BuscarPartidas com a assinatura correta
```

### 2. **Zero Values e Error Handling**
```go
// Conversão segura com fallback para zero value
golsCasa, _ := strconv.Atoi(e.HomeScore) // Se falhar, golsCasa = 0
```

### 3. **Context para Cancelamento**
```go
// Permite cancelamento de requisições longas
req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
```

### 4. **Composição ao invés de Herança**
```go
type Repository struct {
    client  *http.Client    // Composição
    baseURL string
    apiKey  string
}
```

---

## 🔧 Dependências

### Principais Bibliotecas

| Biblioteca | Versão | Propósito |
|------------|--------|-----------|
| `chi/v5` | v5.2.3 | Router HTTP minimalista |
| `godotenv` | v1.5.1 | Carregamento de variáveis de ambiente |

### Justificativas das Escolhas

**Chi Router**:
- ✅ Extremamente leve e rápido
- ✅ Compatible com `http.Handler` padrão
- ✅ Middleware support nativo
- ✅ Ideal para APIs simples

**godotenv**:
- ✅ Facilita desenvolvimento local
- ✅ Separação de configuração do código
- ✅ Padrão amplamente adotado

---

## 🎯 Otimizações para Galaxy Watch

### 1. **JSON Minimalista**
```json
{
    "id": 123,
    "data": "2025-09-02T15:30:00Z",
    "status": "Match Finished",
    "time_casa": "Flamengo",
    "time_fora": "Vasco",
    "logo_casa": "url_logo",
    "logo_fora": "url_logo",
    "gols_casa": 2,
    "gols_fora": 1
}
```

### 2. **Timeout Configurado**
- HTTP Client com timeout de 10 segundos
- Evita travamentos no smartwatch

### 3. **Error Handling Robusto**
- Logs detalhados para debugging
- Respostas de erro consistentes
- Fallbacks para dados malformados

---

## 🔮 Próximos Passos (Roadmap)

### Melhorias Técnicas
1. **Configuração via Environment Variables**
2. **Cache Redis** para reduzir latência
3. **Rate Limiting** para proteger a API
4. **Metrics e Monitoring** (Prometheus)
5. **Testes unitários e de integração**

### Funcionalidades
1. **Múltiplas ligas** (Libertadores, Copa do Brasil)
2. **Filtros por time**
3. **Notificações push**
4. **Favoritos do usuário**

---

## 🏆 Pontos Fortes da Implementação

### ✅ **Clean Architecture**
- Separação clara de responsabilidades
- Facilita manutenção e evolução

### ✅ **Testabilidade**
- Interfaces facilitam criação de mocks
- Dependency injection permite testes isolados

### ✅ **Flexibilidade**
- Fácil troca de APIs externas
- Adaptação para diferentes fontes de dados

### ✅ **Performance**
- HTTP client reutilizável
- Serialização JSON otimizada
- Timeouts adequados

### ✅ **Simplicidade**
- MVP focado no essencial
- Código limpo e legível
- Dependências mínimas

---

## 📝 Convenções do Código

### Nomenclatura
- **Packages**: lowercase (`domain`, `thesportsdb`)
- **Structs**: PascalCase (`Partida`, `PartidaHandler`)
- **Interfaces**: PascalCase com sufixo descritivo (`FutebolDataProvider`)
- **Métodos**: PascalCase (`BuscarPartidas`)
- **Variáveis**: camelCase (`dataProvider`, `partidaHandler`)

### Organização
- **Imports**: Separados por grupos (stdlib, external, internal)
- **Errors**: Wrap com contexto usando `fmt.Errorf`
- **JSON Tags**: snake_case para compatibilidade com APIs externas

---

## 🎓 Aprendizados para Iniciantes em Go

### 1. **Diferenças do Go**
- Sem classes, apenas structs e funções
- Interfaces implícitas
- Error handling explícito (sem exceptions)
- Garbage collector automático

### 2. **Boas Práticas Aplicadas**
- Sempre verificar erros
- Usar context.Context para cancelamento
- Preferir composição sobre herança
- Interfaces pequenas e focadas

### 3. **Idiomas do Go**
- `if err != nil` é o padrão
- Zero values são úteis
- `defer` para limpeza de recursos
- Channels para concorrência (não usado neste MVP)

---

## 📚 Recursos para Aprofundamento

- [Effective Go](https://golang.org/doc/effective_go.html)
- [Go by Example](https://gobyexample.com/)
- [Clean Architecture - Uncle Bob](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [The Go Programming Language](https://golang.org/doc/)

---

*Esta documentação evolui junto com o projeto. Para dúvidas ou sugestões, consulte os comentários no código ou abra uma issue.*