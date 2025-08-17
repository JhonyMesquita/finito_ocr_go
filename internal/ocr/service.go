package ocr

import (
	"context"
	"fmt"
	"time"

	"ocr_go/internal/models"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

// MockService é uma implementação simulada do serviço OCR para desenvolvimento
type MockService struct {
	logger    *logrus.Logger
	processes map[string]*ProcessInfo
}

// NewMockService cria um novo serviço mock
func NewMockService(logger *logrus.Logger) *MockService {
	return &MockService{
		logger:    logger,
		processes: make(map[string]*ProcessInfo),
	}
}

// ProcessarCupom simula o processamento de um cupom fiscal e retorna o texto bruto
func (s *MockService) ProcessarCupom(ctx context.Context, arquivo []byte, nomeArquivo string) (*models.ResponseOCR, error) {
	processID := uuid.New().String()
	
	// Criar processo
	process := &ProcessInfo{
		ID:         processID,
		Status:     models.StatusProcessando,
		Progresso:  0,
		Mensagem:   "Iniciando processamento mock",
		DataInicio: time.Now(),
	}
	s.processes[processID] = process
	
	// Processar em background
	go s.processarEmBackground(ctx, processID, arquivo, nomeArquivo)
	
	return &models.ResponseOCR{
		ID:                 processID,
		Status:             models.StatusProcessando,
		Mensagem:           "Processamento mock iniciado",
		DataProcessamento:  time.Now(),
	}, nil
}

// ObterStatus retorna o status de um processo
func (s *MockService) ObterStatus(processID string) (*models.StatusResponse, error) {
	process, exists := s.processes[processID]
	if !exists {
		return nil, fmt.Errorf("processo não encontrado: %s", processID)
	}
	
	return &models.StatusResponse{
		ID:                 process.ID,
		Status:             process.Status,
		Progresso:          process.Progresso,
		Mensagem:           process.Mensagem,
		DataProcessamento:  process.DataInicio,
		DataConclusao:      process.DataFim,
		TextoBruto:         process.TextoBruto,
	}, nil
}

func (s *MockService) processarEmBackground(ctx context.Context, processID string, arquivo []byte, nomeArquivo string) {
	process := s.processes[processID]
	
	// Simular processamento com delays
	time.Sleep(100 * time.Millisecond)
	process.Progresso = 25
	process.Mensagem = "Simulando validação de arquivo"
	
	time.Sleep(100 * time.Millisecond)
	process.Progresso = 50
	process.Mensagem = "Simulando processamento de imagem com OpenCV"
	
	time.Sleep(100 * time.Millisecond)
	process.Progresso = 75
	process.Mensagem = "Simulando execução de OCR"
	
	time.Sleep(100 * time.Millisecond)
	process.Progresso = 100
	process.Mensagem = "Processamento mock concluído"
	
	// Criar texto simulado do cupom (texto bruto para o NestJS processar)
	textoSimulado := `CUPOM FISCAL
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
	
	// Atualizar processo
	process.Status = models.StatusConcluido
	process.DataFim = &[]time.Time{time.Now()}[0]
	process.TextoBruto = textoSimulado
	
	s.logger.Infof("Processamento mock %s concluído com sucesso", processID)
}

// ValidarArquivo simula validação de arquivo
func (s *MockService) validarArquivo(arquivo []byte) error {
	if len(arquivo) == 0 {
		return fmt.Errorf("arquivo vazio")
	}
	
	if len(arquivo) > 10*1024*1024 { // 10MB
		return fmt.Errorf("arquivo muito grande")
	}
	
	return nil
}
