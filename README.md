# Desafio Client-Server API

## Como rodar

Na raiz do projeto, abra **dois terminais**.

### 1. Server

```bash
go run ./cmd/server
```

O servidor sobe em `http://localhost:8080` e expõe o endpoint `/cotacao`.

### 2. Client

Com o server já rodando:

```bash
go run ./cmd/client
```

O client consulta o server, recebe o valor do câmbio (`bid`) e salva no arquivo `cotacao.txt` no formato:

```text
Dólar: {valor}
```
