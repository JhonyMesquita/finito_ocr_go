package ocr

import (
	"testing"
	"time"

	"github.com/sirupsen/logrus"
)

func TestNewService(t *testing.T) {
	logger := logrus.New()
	service := NewService("/usr/bin/tesseract", logger)
	
	if service == nil {
		t.Fatal("Service não deveria ser nil")
	}
	
	if service.tesseractPath != "/usr/bin/tesseract" {
		t.Errorf("TesseractPath esperado: /usr/bin/tesseract, obtido: %s", service.tesseractPath)
	}
	
	if service.logger != logger {
		t.Error("Logger não foi configurado corretamente")
	}
	
	if service.processes == nil {
		t.Error("Mapa de processos não foi inicializado")
	}
}

func TestValidarArquivo(t *testing.T) {
	logger := logrus.New()
	service := NewService("/usr/bin/tesseract", logger)
	
	tests := []struct {
		name    string
		arquivo []byte
		wantErr bool
	}{
		{
			name:    "arquivo vazio",
			arquivo: []byte{},
			wantErr: true,
		},
		{
			name:    "arquivo válido",
			arquivo: []byte("conteudo valido"),
			wantErr: false,
		},
		{
			name:    "arquivo muito grande",
			arquivo: make([]byte, 11*1024*1024), // 11MB
			wantErr: true,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.validarArquivo(tt.arquivo)
			if (err != nil) != tt.wantErr {
				t.Errorf("validarArquivo() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestExtrairCNPJ(t *testing.T) {
	logger := logrus.New()
	service := NewService("/usr/bin/tesseract", logger)
	
	tests := []struct {
		name     string
		texto    string
		expected string
	}{
		{
			name:     "CNPJ com pontuação",
			texto:    "CNPJ: 12.345.678/0001-90",
			expected: "12.345.678/0001-90",
		},
		{
			name:     "CNPJ sem pontuação",
			texto:    "CNPJ: 12345678000190",
			expected: "12345678000190",
		},
		{
			name:     "texto sem CNPJ",
			texto:    "Texto sem CNPJ",
			expected: "",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.extrairCNPJ(tt.texto)
			if result != tt.expected {
				t.Errorf("extrairCNPJ() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestExtrairData(t *testing.T) {
	logger := logrus.New()
	service := NewService("/usr/bin/tesseract", logger)
	
	tests := []struct {
		name     string
		texto    string
		expected time.Time
	}{
		{
			name:     "data com barra",
			texto:    "Data: 01/01/2024",
			expected: time.Date(2024, 1, 1, 0, 0, 0, 0, time.Local),
		},
		{
			name:     "data com hífen",
			texto:    "Data: 01-01-2024",
			expected: time.Date(2024, 1, 1, 0, 0, 0, 0, time.Local),
		},
		{
			name:     "texto sem data",
			texto:    "Texto sem data",
			expected: time.Time{},
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.extrairData(tt.texto)
			if !result.Equal(tt.expected) {
				t.Errorf("extrairData() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestExtrairHora(t *testing.T) {
	logger := logrus.New()
	service := NewService("/usr/bin/tesseract", logger)
	
	tests := []struct {
		name     string
		texto    string
		expected string
	}{
		{
			name:     "hora com segundos",
			texto:    "Hora: 10:30:45",
			expected: "10:30:45",
		},
		{
			name:     "hora sem segundos",
			texto:    "Hora: 10:30",
			expected: "10:30",
		},
		{
			name:     "texto sem hora",
			texto:    "Texto sem hora",
			expected: "",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.extrairHora(tt.texto)
			if result != tt.expected {
				t.Errorf("extrairHora() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestExtrairValorTotal(t *testing.T) {
	logger := logrus.New()
	service := NewService("/usr/bin/tesseract", logger)
	
	tests := []struct {
		name     string
		texto    string
		expected float64
	}{
		{
			name:     "total com R$",
			texto:    "TOTAL: R$ 25,50",
			expected: 25.50,
		},
		{
			name:     "total sem R$",
			texto:    "TOTAL: 25,50",
			expected: 25.50,
		},
		{
			name:     "texto sem total",
			texto:    "Texto sem total",
			expected: 0,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.extrairValorTotal(tt.texto)
			if result != tt.expected {
				t.Errorf("extrairValorTotal() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestExtrairCodigoBarras(t *testing.T) {
	logger := logrus.New()
	service := NewService("/usr/bin/tesseract", logger)
	
	tests := []struct {
		name     string
		texto    string
		expected string
	}{
		{
			name:     "código EAN-13",
			texto:    "Código: 7891234567890",
			expected: "7891234567890",
		},
		{
			name:     "código EAN-8",
			texto:    "Código: 12345678",
			expected: "12345678",
		},
		{
			name:     "texto sem código",
			texto:    "Texto sem código",
			expected: "",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.extrairCodigoBarras(tt.texto)
			if result != tt.expected {
				t.Errorf("extrairCodigoBarras() = %v, want %v", result, tt.expected)
			}
		})
	}
}
