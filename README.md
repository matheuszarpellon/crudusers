# 🎯 API CRUD de Usuários em Go

**Desafio 2 - Formação Go da Rocketseat**

API RESTful para gerenciamento de usuários utilizando Go, com operações CRUD completas e armazenamento em memória. Este projeto demonstra conceitos fundamentais de desenvolvimento web em Go, incluindo roteamento, validação de dados e tratamento de erros.

## 🚀 Tecnologias

- **Go** 1.x
- **Chi** - Roteador HTTP leve e expressivo
- **Validator** - Validação de estruturas
- **Google UUID** - Geração de IDs únicos

## 📋 Estrutura do Usuário

```json
{
  "id": "uuid-gerado-automaticamente",
  "firstname": "Jane",
  "lastname": "Doe",
  "bio": "Uma biografia com no mínimo 20 caracteres"
}
```

### Validações

- `firstname`: obrigatório
- `lastname`: obrigatório
- `bio`: obrigatório

## 🔌 Endpoints

### 1. Criar Usuário
```
POST /api/users
```

**Body:**
```json
{
  "firstname": "Jane",
  "lastname": "Doe",
  "bio": "Desenvolvedora apaixonada por Go e tecnologias backend modernas"
}
```

**Respostas:**
- `201 Created`: Usuário criado com sucesso
- `422 Unprocessable Entity`: JSON inválido
- `400 Bad Request`: Campos obrigatórios faltando

---

### 2. Listar Todos os Usuários
```
GET /api/users
```

**Respostas:**
- `200 OK`: Retorna array com todos os usuários

---

### 3. Buscar Usuário por ID
```
GET /api/users/:id
```

**Parâmetros:**
- `id`: UUID do usuário

**Respostas:**
- `200 OK`: Retorna o usuário encontrado
- `404 Not Found`: Usuário não existe

---

### 4. Atualizar Usuário
```
PUT /api/users/:id
```

**Parâmetros:**
- `id`: UUID do usuário

**Body:**
```json
{
  "firstname": "Jane",
  "lastname": "Smith",
  "bio": "Desenvolvedora senior especializada em Go e APIs RESTful"
}
```

**Respostas:**
- `200 OK`: Usuário atualizado com sucesso
- `404 Not Found`: Usuário não existe
- `400 Bad Request`: Campos obrigatórios faltando
- `422 Unprocessable Entity`: JSON inválido

---

### 5. Deletar Usuário
```
DELETE /api/users/:id
```

**Parâmetros:**
- `id`: UUID do usuário

**Respostas:**
- `200 OK`: Retorna o usuário deletado
- `404 Not Found`: Usuário não existe

### 5. Deletar Usuário
```
DELETE /api/users/:id
```

**Parâmetros:**
- `id`: UUID do usuário

**Respostas:**
- `200 OK`: Retorna o usuário deletado
- `404 Not Found`: Usuário não existe
- `500 Internal Server Error`: Erro ao deletar

---

## 🔧 Como Executar

### Instalação das dependências:
```bash
go mod tidy
```

### Executar a aplicação:
```bash
go run .
```

O servidor estará disponível em: `http://localhost:8080`

---

## 📝 Exemplos de Uso com CURL

### Criar um novo usuário:
```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"firstname":"Jane","lastname":"Doe","bio":"Desenvolvedora apaixonada por Go e tecnologias backend modernas"}'
```

### Listar todos os usuários:
```bash
curl http://localhost:8080/api/users
```

### Buscar usuário por ID:
```bash
curl http://localhost:8080/api/users/{id}
```

### Atualizar usuário:
```bash
curl -X PUT http://localhost:8080/api/users/{id} \
  -H "Content-Type: application/json" \
  -d '{"firstname":"Jane","lastname":"Smith","bio":"Desenvolvedora senior especializada em Go e APIs RESTful"}'
```

### Deletar usuário:
```bash
curl -X DELETE http://localhost:8080/api/users/{id}
```

---

## 🔒 Características

- ✅ Operações CRUD completas
- ✅ Validação de dados com struct tags
- ✅ Middleware de logging automático
- ✅ Recuperação de panics
- ✅ IDs únicos com UUID
- ✅ Armazenamento em memória (map)
- ✅ Roteamento com Chi
- ✅ Respostas padronizadas em JSON

---

## 📁 Estrutura do Projeto

```
crudusers/
├── api/
│   └── api.go           # Handlers e roteamento
├── endpoints/
│   ├── users.go         # Lógica de negócio
│   └── utils.go         # Funções auxiliares
├── structs/
│   └── user.go          # Estruturas de dados
├── main.go              # Ponto de entrada
└── README.md
```

---

## 🎯 Formato de Erro

Todas as respostas de erro seguem o padrão:
```json
{
  "error": "Descrição do erro"
}
```
