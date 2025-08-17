.PHONY: help build run test clean docker-build docker-run docker-stop install-deps lint swagger

# Variáveis
APP_NAME=ocr-cupom-fiscal
BINARY_NAME=main
DOCKER_IMAGE=ocr-cupom-fiscal

# Ajuda
help:
	@echo "Comandos disponíveis:"
	@echo "  build         - Compilar a aplicação (modo mock)"
	@echo "  build-mock    - Compilar em modo mock (sem dependências)"
	@echo "  build-prod    - Compilar em modo produção (Imaging + Tesseract)"
	@echo "  run           - Executar a aplicação localmente"
	@echo "  test          - Executar testes"
	@echo "  clean         - Limpar arquivos de build"
	@echo "  docker-build  - Construir imagem Docker"
	@echo "  docker-run    - Executar com Docker Compose"
	@echo "  docker-stop   - Parar Docker Compose"
	@echo "  install-deps  - Instalar dependências"
	@echo "  lint          - Executar linter"
	@echo "  check-tesseract - Verificar instalação do Tesseract"

# Instalar dependências
install-deps:
	@echo "Instalando dependências..."
	go mod download
	go mod tidy

# Compilar
build:
	@echo "Compilando aplicação..."
	go build -o $(BINARY_NAME) main.go

# Compilar sem Tesseract (modo mock)
build-mock:
	@echo "Compilando aplicação em modo MOCK..."
	go build -tags mock -o $(BINARY_NAME) main.go

# Compilar com Imaging + Tesseract (modo produção)
build-prod:
	@echo "Compilando aplicação em modo PRODUÇÃO (Imaging + Tesseract)..."
	go build -tags "!mock" -o $(BINARY_NAME)-prod .

# Executar localmente
run:
	@echo "Executando aplicação..."
	go run main.go

# Executar testes
test:
	@echo "Executando testes..."
	go test -v ./...

# Executar testes com cobertura
test-coverage:
	@echo "Executando testes com cobertura..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

# Limpar
clean:
	@echo "Limpando arquivos..."
	rm -f $(BINARY_NAME)
	rm -f coverage.out
	rm -rf uploads/*
	rm -rf logs/*

# Linter
lint:
	@echo "Executando linter..."
	golangci-lint run

# Swagger
swagger:
	@echo "Gerando documentação Swagger..."
	swag init -g main.go

# Docker
docker-build:
	@echo "Construindo imagem Docker..."
	docker build -t $(DOCKER_IMAGE) .

docker-run:
	@echo "Executando com Docker Compose..."
	docker-compose up --build

docker-stop:
	@echo "Parando Docker Compose..."
	docker-compose down

# Desenvolvimento
dev: install-deps build run

# Produção
prod: docker-build docker-run

# Instalar ferramentas de desenvolvimento
install-tools:
	@echo "Instalando ferramentas de desenvolvimento..."
	go install github.com/swaggo/swag/cmd/swag@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Verificar dependências
check-deps:
	@echo "Verificando dependências..."
	go mod verify
	go list -m all

# Formatar código
fmt:
	@echo "Formatando código..."
	go fmt ./...

# Vet do código
vet:
	@echo "Executando go vet..."
	go vet ./...

# Verificar se Tesseract está instalado
check-tesseract:
	@echo "Verificando instalação do Tesseract..."
	@which tesseract || (echo "Tesseract não encontrado. Instale com: sudo apt-get install tesseract-ocr tesseract-ocr-por" && exit 1)
	@tesseract --version

# Setup completo do ambiente
setup: install-tools install-deps check-tesseract
	@echo "Ambiente configurado com sucesso!"

# Health check
health:
	@echo "Verificando saúde da aplicação..."
	@curl -f http://localhost:8080/health || echo "Aplicação não está respondendo"

# Logs
logs:
	@echo "Exibindo logs..."
	docker-compose logs -f ocr-api
