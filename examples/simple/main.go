package main

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	fmt.Println("🚀 Exemplo de uso da API OCR Cupom Fiscal")
	fmt.Println("==========================================")

	// URL da API
	apiURL := "http://localhost:8080"

	// Verificar se a API está rodando
	if !checkHealth(apiURL) {
		fmt.Println("❌ API não está rodando. Execute 'go run main.go' primeiro.")
		return
	}

	// Exemplo de upload de arquivo
	uploadExample(apiURL)

	// Exemplo de consulta de status
	statusExample(apiURL)
}

func checkHealth(apiURL string) bool {
	resp, err := http.Get(apiURL + "/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == 200
}

func uploadExample(apiURL string) {
	fmt.Println("\n📤 Exemplo de Upload de Cupom")
	fmt.Println("-------------------------------")

	// Criar um arquivo de exemplo (simulado)
	fileContent := []byte("CUPOM FISCAL\nCNPJ: 12.345.678/0001-90\nTOTAL: R$ 25,50")
	
	// Criar buffer para multipart
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	
	// Adicionar arquivo
	part, err := writer.CreateFormFile("arquivo", "cupom_exemplo.txt")
	if err != nil {
		fmt.Printf("❌ Erro ao criar form: %v\n", err)
		return
	}
	
	part.Write(fileContent)
	writer.Close()
	
	// Fazer requisição
	req, err := http.NewRequest("POST", apiURL+"/api/v1/ocr/cupom", &buf)
	if err != nil {
		fmt.Printf("❌ Erro ao criar requisição: %v\n", err)
		return
	}
	
	req.Header.Set("Content-Type", writer.FormDataContentType())
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("❌ Erro na requisição: %v\n", err)
		return
	}
	defer resp.Body.Close()
	
	// Ler resposta
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("❌ Erro ao ler resposta: %v\n", err)
		return
	}
	
	fmt.Printf("📋 Status: %d\n", resp.StatusCode)
	fmt.Printf("📄 Resposta: %s\n", string(body))
}

func statusExample(apiURL string) {
	fmt.Println("\n📊 Exemplo de Consulta de Status")
	fmt.Println("----------------------------------")
	
	// Simular consulta de status (ID fictício)
	processID := "exemplo-123"
	
	resp, err := http.Get(apiURL + "/api/v1/ocr/status/" + processID)
	if err != nil {
		fmt.Printf("❌ Erro na requisição: %v\n", err)
		return
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("❌ Erro ao ler resposta: %v\n", err)
		return
	}
	
	fmt.Printf("📋 Status: %d\n", resp.StatusCode)
	fmt.Printf("📄 Resposta: %s\n", string(body))
}

// Função para criar um arquivo de imagem de exemplo
func createSampleImage() error {
	// Criar diretório se não existir
	dir := "./samples"
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	
	// Criar arquivo de exemplo simples
	filePath := filepath.Join(dir, "cupom_exemplo.txt")
	content := `CUPOM FISCAL
================

EMPRESA EXEMPLO LTDA
CNPJ: 12.345.678/0001-90
Endereço: Rua Exemplo, 123

Data: 01/01/2024
Hora: 10:30:00
Cupom: 001234

ITENS:
1. Produto A - Qtd: 2 - R$ 10,00 - Total: R$ 20,00
2. Produto B - Qtd: 1 - R$ 5,50 - Total: R$ 5,50

Subtotal: R$ 25,50
ICMS: R$ 4,59
Total: R$ 25,50

Forma de Pagamento: DINHEIRO
Código de Barras: 7891234567890

Obrigado pela preferência!`
	
	return os.WriteFile(filePath, []byte(content), 0644)
}
