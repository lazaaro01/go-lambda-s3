# File Upload Lambda com Golang + MinIO

Este projeto é um **serviço de upload de arquivos CSV/TXT** desenvolvido em **Golang**, com foco em arquitetura backend e infraestrutura.  
Os arquivos enviados são armazenados em um **Object Storage compatível com S3 (MinIO)**, simulando o comportamento de uma **função Lambda**.

O frontend é propositalmente simples (HTML + Bootstrap), pois o foco do projeto está no **backend e na integração com storage**.

---

## 🧠 Objetivo do Projeto

- Praticar Golang voltado para backend e infraestrutura
- Trabalhar com upload de arquivos (`multipart/form-data`)
- Integrar com Object Storage (MinIO – compatível com AWS S3)
- Simular uma arquitetura serverless / lambda-like
- Entender CORS, handlers HTTP e separação de responsabilidades

---

## 🛠️ Tecnologias Utilizadas

### Backend
- **Golang**
- `net/http`
- MinIO Go SDK

### Storage
- **MinIO** (Object Storage S3-compatible)

### Frontend
- HTML5
- Bootstrap 5
- JavaScript (Fetch API)

### Infra
- Docker
- Docker Compose (MinIO)

---

## 📂 Estrutura do Projeto

```text
file-upload-lambda/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── handler/
│   │   └── upload.go
│   └── storage/
│       └── minio.go
├── web/
│   └── index.html
├── docker-compose.yml
├── go.mod
├── go.sum
└── README.md