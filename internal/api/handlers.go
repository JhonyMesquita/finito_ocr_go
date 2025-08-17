package api

import (
	"context"
	"net/http"
	"strconv"

	"ocr_go/internal/models"
	"ocr_go/internal/storage"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type Handlers struct {
	ocrService     interface {
		ProcessarCupom(ctx context.Context, arquivo []byte, nomeArquivo string) (*models.ResponseOCR, error)
		ObterStatus(processID string) (*models.StatusResponse, error)
	}
	storageService *storage.Service
	logger         *logrus.Logger
}

func NewHandlers(ocrService interface {
	ProcessarCupom(ctx context.Context, arquivo []byte, nomeArquivo string) (*models.ResponseOCR, error)
	ObterStatus(processID string) (*models.StatusResponse, error)
}, storageService *storage.Service, logger *logrus.Logger) *Handlers {
	return &Handlers{
		ocrService:     ocrService,
		storageService: storageService,
		logger:         logger,
	}
}

// ProcessarCupom processa um cupom fiscal via OCR
// @Summary Processar cupom fiscal
// @Description Envia uma imagem de cupom fiscal para processamento OCR
// @Tags OCR
// @Accept multipart/form-data
// @Produce json
// @Param arquivo formData file true "Imagem do cupom fiscal"
// @Success 200 {object} models.ResponseOCR
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/ocr/cupom [post]
func (h *Handlers) ProcessarCupom(c *gin.Context) {
	// Obter arquivo do formulário
	file, err := c.FormFile("arquivo")
	if err != nil {
		h.logger.Errorf("Erro ao obter arquivo: %v", err)
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Arquivo não fornecido",
			Message: "É necessário enviar um arquivo via 'arquivo'",
		})
		return
	}

	// Salvar arquivo no storage
	nomeArquivo, err := h.storageService.SalvarArquivo(file)
	if err != nil {
		h.logger.Errorf("Erro ao salvar arquivo: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Erro interno",
			Message: "Não foi possível salvar o arquivo",
		})
		return
	}

	// Ler arquivo para processamento
	conteudo, err := h.storageService.LerArquivo(nomeArquivo)
	if err != nil {
		h.logger.Errorf("Erro ao ler arquivo: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Erro interno",
			Message: "Não foi possível ler o arquivo salvo",
		})
		return
	}

	// Processar cupom via OCR
	response, err := h.ocrService.ProcessarCupom(c.Request.Context(), conteudo, nomeArquivo)
	if err != nil {
		h.logger.Errorf("Erro ao processar cupom: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Erro interno",
			Message: "Não foi possível processar o cupom",
		})
		return
	}

	h.logger.Infof("Cupom enviado para processamento: %s", response.ID)
	c.JSON(http.StatusOK, response)
}

// ObterStatus retorna o status de um processamento
// @Summary Obter status do processamento
// @Description Consulta o status de um processamento OCR pelo ID
// @Tags OCR
// @Produce json
// @Param id path string true "ID do processamento"
// @Success 200 {object} models.StatusResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/ocr/status/{id} [get]
func (h *Handlers) ObterStatus(c *gin.Context) {
	processID := c.Param("id")
	if processID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "ID não fornecido",
			Message: "É necessário fornecer um ID de processamento",
		})
		return
	}

	status, err := h.ocrService.ObterStatus(processID)
	if err != nil {
		h.logger.Errorf("Erro ao obter status: %v", err)
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "Processo não encontrado",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, status)
}

// ListarArquivos retorna lista de arquivos no storage
// @Summary Listar arquivos
// @Description Lista todos os arquivos armazenados no sistema
// @Tags Storage
// @Produce json
// @Success 200 {array} string
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/storage/arquivos [get]
func (h *Handlers) ListarArquivos(c *gin.Context) {
	arquivos, err := h.storageService.ListarArquivos()
	if err != nil {
		h.logger.Errorf("Erro ao listar arquivos: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Erro interno",
			Message: "Não foi possível listar os arquivos",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"arquivos": arquivos,
		"total":    len(arquivos),
	})
}

// ObterInformacoesArquivo retorna informações sobre um arquivo específico
// @Summary Obter informações do arquivo
// @Description Retorna informações detalhadas sobre um arquivo específico
// @Tags Storage
// @Produce json
// @Param nome path string true "Nome do arquivo"
// @Success 200 {object} storage.ArquivoInfo
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/storage/arquivos/{nome} [get]
func (h *Handlers) ObterInformacoesArquivo(c *gin.Context) {
	nomeArquivo := c.Param("nome")
	if nomeArquivo == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Nome não fornecido",
			Message: "É necessário fornecer o nome do arquivo",
		})
		return
	}

	info, err := h.storageService.ObterInformacoesArquivo(nomeArquivo)
	if err != nil {
		h.logger.Errorf("Erro ao obter informações do arquivo: %v", err)
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "Arquivo não encontrado",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, info)
}

// ExcluirArquivo remove um arquivo do storage
// @Summary Excluir arquivo
// @Description Remove um arquivo específico do sistema
// @Tags Storage
// @Produce json
// @Param nome path string true "Nome do arquivo"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/storage/arquivos/{nome} [delete]
func (h *Handlers) ExcluirArquivo(c *gin.Context) {
	nomeArquivo := c.Param("nome")
	if nomeArquivo == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Nome não fornecido",
			Message: "É necessário fornecer o nome do arquivo",
		})
		return
	}

	if err := h.storageService.ExcluirArquivo(nomeArquivo); err != nil {
		h.logger.Errorf("Erro ao excluir arquivo: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Erro interno",
			Message: "Não foi possível excluir o arquivo",
		})
		return
	}

	c.JSON(http.StatusOK, SuccessResponse{
		Message: "Arquivo excluído com sucesso",
		Data: gin.H{
			"arquivo": nomeArquivo,
		},
	})
}

// DownloadArquivo permite download de um arquivo
// @Summary Download de arquivo
// @Description Permite o download de um arquivo específico
// @Tags Storage
// @Produce application/octet-stream
// @Param nome path string true "Nome do arquivo"
// @Success 200 {file} file
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/storage/arquivos/{nome}/download [get]
func (h *Handlers) DownloadArquivo(c *gin.Context) {
	nomeArquivo := c.Param("nome")
	if nomeArquivo == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Nome não fornecido",
			Message: "É necessário fornecer o nome do arquivo",
		})
		return
	}

	conteudo, err := h.storageService.LerArquivo(nomeArquivo)
	if err != nil {
		h.logger.Errorf("Erro ao ler arquivo para download: %v", err)
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "Arquivo não encontrado",
			Message: err.Error(),
		})
		return
	}

	// Configurar headers para download
	c.Header("Content-Disposition", "attachment; filename="+nomeArquivo)
	c.Header("Content-Type", "application/octet-stream")
	c.Header("Content-Length", strconv.Itoa(len(conteudo)))
	
	c.Data(http.StatusOK, "application/octet-stream", conteudo)
}

// ErrorResponse representa uma resposta de erro
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// SuccessResponse representa uma resposta de sucesso
type SuccessResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
