# OCR Cupom Fiscal API

Microserviço OCR em Go para processamento de cupons fiscais utilizando Imaging e Tesseract.

## 🚀 Características

- **API REST** com endpoints para upload e processamento de imagens
- **Processamento de imagem com Imaging** para pré-tratamento
- **Integração com Tesseract** para reconhecimento de texto
- **Processamento assíncrono** com acompanhamento de status
- **Retorno de texto bruto** para processamento pelo NestJS
- **Containerização** com Docker
- **Logs estruturados** com Logrus

## 📋 Arquitetura

### Fluxo de Processamento

```
1. NestJS envia imagem → Go API
2. Go processa imagem com Imaging:
   - Converte para escala de cinza
   - Aplica threshold adaptativo
   - Ajusta nitidez com filtros
   - Reduz ruído e aplica cropping
3. Go executa OCR com Tesseract
4. Go retorna texto bruto para NestJS
5. NestJS faz parsing e estruturação dos dados
6. NestJS salva no banco de dados
```

### Responsabilidades

- **Go (Este microserviço)**: Processamento de imagem + OCR
- **NestJS**: Parsing do texto, estruturação de dados, persistência

## 📋 Pré-requisitos

- Go 1.23+
- Tesseract OCR 5.0+
- Leptonica (dependência do Tesseract)
- Docker (opcional)

## 🛠️ Instalação

### Instalação Local

1. **Clonar o repositório:**
```bash
git clone <repository-url>
cd ocr_go
```

2. **Instalar dependências:**
```bash
go mod tidy
```

3. **Instalar Tesseract e dependências:**
```bash
# Ubuntu/Debian
sudo apt-get install tesseract-ocr tesseract-ocr-por libleptonica-dev

# macOS
brew install tesseract tesseract-lang leptonica
```



5. **Configurar variáveis de ambiente:**
```bash
cp env.example .env
# Editar .env com suas configurações
```

6. **Executar a aplicação:**
```bash
# Modo normal (com Imaging e Tesseract)
go run main.go

# Modo mock (para desenvolvimento sem dependências)
go run -tags mock main.go
```

### Instalação com Docker

1. **Executar com Docker Compose:**
```bash
docker-compose up --build
```

## 📚 Uso da API

### Endpoints Principais

#### Processar Cupom Fiscal
```http
POST /api/v1/ocr/cupom
Content-Type: multipart/form-data

arquivo: [imagem do cupom]
```

**Resposta:**
```json
{
  "id": "uuid-do-processamento",
  "status": "processando",
  "mensagem": "Processamento iniciado",
  "data_processamento": "2024-01-01T10:00:00Z"
}
```

#### Consultar Status
```http
GET /api/v1/ocr/status/{id}
```

**Resposta:**
```json
{
  "id": "uuid-do-processamento",
  "status": "concluido",
  "progresso": 100,
  "mensagem": "Processamento concluído com sucesso",
  "data_processamento": "2024-01-01T10:00:00Z",
  "texto_bruto": "CUPOM FISCAL\nEMPRESA EXEMPLO LTDA\n..."
}
```

#### Documentação da API
```http
GET /docs
```

#### Health Check
```http
GET /health
```

### Exemplo de Integração com NestJS

```typescript
// NestJS - Enviar imagem para Go
const formData = new FormData();
formData.append('arquivo', imageFile);

const response = await this.httpService.post(
  'http://localhost:8080/api/v1/ocr/cupom',
  formData
).toPromise();

const processId = response.data.id;

// Consultar status até concluir
let status;
do {
  status = await this.httpService.get(
    `http://localhost:8080/api/v1/ocr/status/${processId}`
  ).toPromise();
  
  if (status.data.status === 'concluido') {
    const textoBruto = status.data.texto_bruto;
    
    // Processar texto com regex/NLP
    const cupomEstruturado = this.parsearCupom(textoBruto);
    
    // Salvar no banco
    await this.cupomService.save(cupomEstruturado);
    break;
  }
  
  await new Promise(resolve => setTimeout(resolve, 1000));
} while (status.data.status === 'processando');
```

## 🔧 Configuração

### Variáveis de Ambiente

| Variável | Descrição | Padrão |
|----------|-----------|---------|
| `PORT` | Porta do servidor | `8080` |
| `ENVIRONMENT` | Ambiente (development/production) | `development` |
| `LOG_LEVEL` | Nível de log | `info` |
| `TESSERACT_PATH` | Caminho para o executável Tesseract | `/usr/bin/tesseract` |
| `UPLOAD_DIR` | Diretório para uploads | `./uploads` |
| `MAX_FILE_SIZE` | Tamanho máximo de arquivo (bytes) | `10485760` (10MB) |
| `ALLOWED_TYPES` | Tipos de arquivo permitidos | `jpg,jpeg,png,pdf` |

## 📊 Monitoramento

### Health Check
```http
GET /health
```

### Logs
A aplicação utiliza Logrus para logs estruturados em JSON, facilitando integração com sistemas de monitoramento.

## 📖 Documentação

### **Documentação da API**
- **Desenvolvimento:** http://localhost:8080/docs
- **Produção:** https://seu-dominio.com/docs

### **Documentação Técnica**
- **[Fase 1 - Implementação Base](docs/FASE_1_IMPLEMENTACAO.md)** - Documentação completa da implementação
- **[Resumo Executivo Fase 1](docs/RESUMO_EXECUTIVO_FASE_1.md)** - Visão geral dos resultados

### **Testes e Desenvolvimento**
- **[Coleção Postman](docs/OCR_API_Postman_Collection.json)** - Importe no Postman para testar a API
- **[Ambiente Postman](docs/OCR_API_Postman_Environment.json)** - Configurações de ambiente
- **[Guia Postman](docs/GUIA_POSTMAN.md)** - Instruções de uso do Postman

## 🧪 Testes

```bash
# Executar todos os testes
go test ./...

# Executar testes com cobertura
go test -cover ./...

# Executar testes específicos
go test ./internal/ocr
```

## 🚀 Deploy

### Docker
```bash
# Build da imagem
docker build -t ocr-cupom-fiscal .

# Executar container
docker run -p 8080:8080 -e ENVIRONMENT=production ocr-cupom-fiscal
```

### Kubernetes
Exemplo de deployment básico:
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: ocr-cupom-fiscal
spec:
  replicas: 3
  selector:
    matchLabels:
      app: ocr-cupom-fiscal
  template:
    metadata:
      labels:
        app: ocr-cupom-fiscal
    spec:
      containers:
      - name: ocr-api
        image: ocr-cupom-fiscal:latest
        ports:
        - containerPort: 8080
        env:
        - name: ENVIRONMENT
          value: "production"
        - name: PORT
          value: "8080"
```

## 🤝 Contribuição

1. Fork o projeto
2. Crie uma branch para sua feature (`git checkout -b feature/AmazingFeature`)
3. Commit suas mudanças (`git commit -m 'Add some AmazingFeature'`)
4. Push para a branch (`git push origin feature/AmazingFeature`)
5. Abra um Pull Request

## 📄 Licença

Este projeto está sob a licença MIT. Veja o arquivo `LICENSE` para mais detalhes.

## 🆘 Suporte

Para suporte e dúvidas:
- Abra uma issue no GitHub
- Entre em contato com a equipe de desenvolvimento

## 🔮 Roadmap

- [ ] Suporte a múltiplos idiomas
- [ ] Processamento em lote
- [ ] Cache Redis para melhorar performance
- [ ] Métricas com Prometheus
- [ ] Webhook para notificações
- [ ] Interface web para visualização
- [ ] API GraphQL
- [ ] Suporte a PDFs
- [ ] Processamento de imagens em diferentes formatos
