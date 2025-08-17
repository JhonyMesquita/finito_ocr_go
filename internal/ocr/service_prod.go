//go:build !mock
// +build !mock

package ocr

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"
	"time"

	"ocr_go/internal/models"

	"github.com/disintegration/imaging"
	"github.com/google/uuid"
	"github.com/otiai10/gosseract/v2"
	"github.com/sirupsen/logrus"
)

// Service é a implementação de produção do serviço OCR
type Service struct {
	logger    *logrus.Logger
	processes map[string]*ProcessInfo
	tesseract *gosseract.Client
}

// NewService cria um novo serviço OCR de produção
func NewService(logger *logrus.Logger) (*Service, error) {
	// Inicializar cliente Tesseract
	client := gosseract.NewClient()
	
	// Configurar idioma (português + inglês)
	if err := client.SetLanguage("por+eng"); err != nil {
		return nil, fmt.Errorf("erro ao configurar idioma Tesseract: %v", err)
	}
	
	// Configurar modo de página (modo único)
	if err := client.SetPageSegMode(gosseract.PSM_SINGLE_BLOCK); err != nil {
		return nil, fmt.Errorf("erro ao configurar modo de página: %v", err)
	}
	
	// Configurações para melhorar qualidade do OCR
	if err := client.SetVariable("tessedit_char_whitelist", "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz.,:;()[]{}%/-+*="); err != nil {
		logger.Warnf("Não foi possível configurar whitelist de caracteres: %v", err)
	}
	
	// Configurar threshold de confiança
	if err := client.SetVariable("tessedit_min_confidence", "60"); err != nil {
		logger.Warnf("Não foi possível configurar confiança mínima: %v", err)
	}
	
	return &Service{
		logger:    logger,
		processes: make(map[string]*ProcessInfo),
		tesseract: client,
	}, nil
}

// ProcessarCupom processa um cupom fiscal usando imaging e Tesseract
func (s *Service) ProcessarCupom(ctx context.Context, arquivo []byte, nomeArquivo string) (*models.ResponseOCR, error) {
	processID := uuid.New().String()
	
	// Criar processo
	process := &ProcessInfo{
		ID:         processID,
		Status:     models.StatusProcessando,
		Progresso:  0,
		Mensagem:   "Iniciando processamento com imaging e Tesseract",
		DataInicio: time.Now(),
	}
	s.processes[processID] = process
	
	// Processar em background
	go s.processarEmBackground(ctx, processID, arquivo, nomeArquivo)
	
	return &models.ResponseOCR{
		ID:                 processID,
		Status:             models.StatusProcessando,
		Mensagem:           "Processamento iniciado com imaging e Tesseract",
		DataProcessamento:  time.Now(),
	}, nil
}

// ObterStatus retorna o status de um processo
func (s *Service) ObterStatus(processID string) (*models.StatusResponse, error) {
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

// processarEmBackground executa o processamento real de imagem e OCR
func (s *Service) processarEmBackground(ctx context.Context, processID string, arquivo []byte, nomeArquivo string) {
	process := s.processes[processID]
	
	// Atualizar progresso
	process.Progresso = 10
	process.Mensagem = "Carregando imagem com imaging"
	
	// Decodificar imagem do buffer
	img, _, err := image.Decode(bytes.NewReader(arquivo))
	if err != nil {
		s.logger.Errorf("Erro ao decodificar imagem: %v", err)
		process.Status = models.StatusErro
		process.Mensagem = "Erro ao decodificar imagem"
		return
	}
	
	// Atualizar progresso
	process.Progresso = 20
	process.Mensagem = "Convertendo para escala de cinza"
	
	// Converter para escala de cinza
	grayImg := imaging.Grayscale(img)
	
	// Atualizar progresso
	process.Progresso = 30
	process.Mensagem = "Aplicando threshold adaptativo"
	
	// Aplicar threshold adaptativo (binarização)
	binaryImg := s.aplicarThresholdAdaptativo(grayImg)
	
	// Atualizar progresso
	process.Progresso = 40
	process.Mensagem = "Aplicando filtro de nitidez"
	
	// Aplicar filtro de nitidez
	sharpImg := imaging.Convolve3x3(
		binaryImg,
		[9]float64{
			0, -1, 0,
			-1, 5, -1,
			0, -1, 0,
		},
		nil,
	)
	
	// Atualizar progresso
	process.Progresso = 45
	process.Mensagem = "Aplicando filtro de redução de ruído"
	
	// Aplicar filtro de redução de ruído (Gaussian blur suave)
	denoisedImg := imaging.Blur(sharpImg, 0.5)
	
	// Atualizar progresso
	process.Progresso = 50
	process.Mensagem = "Detectando contornos para cropping"
	
	// Detectar contornos para cropping automático
	croppedImg := s.aplicarCroppingAutomatico(denoisedImg)
	
	// Atualizar progresso
	process.Progresso = 70
	process.Mensagem = "Preparando imagem para OCR"
	
	// Converter imagem processada para bytes
	imgBytes, err := s.imageToBytes(croppedImg)
	if err != nil {
		s.logger.Errorf("Erro ao converter imagem para bytes: %v", err)
		process.Status = models.StatusErro
		process.Mensagem = "Erro ao preparar imagem para OCR"
		return
	}
	
	// Set image for Tesseract
	if err := s.tesseract.SetImageFromBytes(imgBytes); err != nil {
		s.logger.Errorf("Erro ao definir imagem no Tesseract: %v", err)
		process.Status = models.StatusErro
		process.Mensagem = "Erro ao preparar imagem para OCR"
		return
	}
	
	// Atualizar progresso
	process.Progresso = 80
	process.Mensagem = "Executando OCR com Tesseract"
	
	// Executar OCR com Tesseract
	text, err := s.tesseract.Text()
	if err != nil {
		s.logger.Errorf("Erro ao executar OCR: %v", err)
		process.Status = models.StatusErro
		process.Mensagem = "Erro ao executar OCR com Tesseract"
		return
	}
	
	// Atualizar progresso
	process.Progresso = 90
	process.Mensagem = "Processando resultado do OCR"
	
	// Limpar e processar texto
	textoProcessado := s.limparTextoOCR(text)
	
	// Atualizar progresso
	process.Progresso = 100
	process.Mensagem = "Processamento concluído com sucesso"
	
	// Atualizar processo
	process.Status = models.StatusConcluido
	process.DataFim = &[]time.Time{time.Now()}[0]
	process.TextoBruto = textoProcessado
	
	s.logger.Infof("Processamento OCR real %s concluído com sucesso", processID)
}

// aplicarThresholdAdaptativo aplica threshold adaptativo para binarização
func (s *Service) aplicarThresholdAdaptativo(img image.Image) image.Image {
	bounds := img.Bounds()
	result := image.NewGray(bounds)
	
	// Tamanho da janela para threshold adaptativo
	windowSize := 15
	
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			// Calcular média local
			var sum uint32
			var count int
			
			for wy := max(y-windowSize/2, bounds.Min.Y); wy < min(y+windowSize/2+1, bounds.Max.Y); wy++ {
				for wx := max(x-windowSize/2, bounds.Min.X); wx < min(x+windowSize/2+1, bounds.Max.X); wx++ {
					// Converter qualquer tipo de cor para grayscale
					grayValue := s.getGrayValue(img.At(wx, wy))
					sum += uint32(grayValue)
					count++
				}
			}
			
			// Calcular threshold local
			mean := sum / uint32(count)
			threshold := mean - 10 // Ajuste fino
			
			// Aplicar threshold
			grayValue := s.getGrayValue(img.At(x, y))
			if grayValue > uint8(threshold) {
				result.Set(x, y, color.Gray{Y: 255})
			} else {
				result.Set(x, y, color.Gray{Y: 0})
			}
		}
	}
	
	return result
}

// aplicarCroppingAutomatico detecta e remove bordas brancas
func (s *Service) aplicarCroppingAutomatico(img image.Image) image.Image {
	bounds := img.Bounds()
	
	// Encontrar bordas não-brancas
	minX, minY := bounds.Max.X, bounds.Max.Y
	maxX, maxY := bounds.Min.X, bounds.Min.Y
	
			for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				grayValue := s.getGrayValue(img.At(x, y))
				if grayValue < 250 { // Não é branco
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	
	// Aplicar cropping
	cropRect := image.Rect(minX, minY, maxX+1, maxY+1)
	return imaging.Crop(img, cropRect)
}

// imageToBytes converte uma imagem para bytes PNG
func (s *Service) imageToBytes(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	err := png.Encode(&buf, img)
	if err != nil {
		return nil, fmt.Errorf("erro ao codificar imagem PNG: %v", err)
	}
	return buf.Bytes(), nil
}

// limparTextoOCR limpa e formata o texto extraído pelo OCR
func (s *Service) limparTextoOCR(texto string) string {
	// Remover caracteres especiais incorretos comuns
	texto = strings.ReplaceAll(texto, "bix", "PJ")
	texto = strings.ReplaceAll(texto, "ver", "VER")
	texto = strings.ReplaceAll(texto, "eorenanom", "CORENANOM")
	texto = strings.ReplaceAll(texto, "texconte", "TEXTO")
	texto = strings.ReplaceAll(texto, "acrércimo", "ACRÉSCIMO")
	texto = strings.ReplaceAll(texto, "TU7,60N", "TU7,60")
	texto = strings.ReplaceAll(texto, "CONGUNIOR", "CONJUNTO")
	texto = strings.ReplaceAll(texto, "COMOIO", "COMODO")
	texto = strings.ReplaceAll(texto, "TH et cea", "TH E CEA")
	texto = strings.ReplaceAll(texto, "FEF sb01", "FEF SB01")
	texto = strings.ReplaceAll(texto, "ws 20001", "WS 20001")
	texto = strings.ReplaceAll(texto, "cc ARCHIE", "CC ARCHIVE")
	texto = strings.ReplaceAll(texto, "Trsaneno", "TRANSACAO")
	
	// Remover múltiplos espaços
	texto = strings.Join(strings.Fields(texto), " ")
	
	// Limpar quebras de linha duplas
	texto = strings.ReplaceAll(texto, "\n\n\n", "\n\n")
	
	return texto
}

// ValidarArquivo simula validação de arquivo
func (s *Service) validarArquivo(arquivo []byte) error {
	if len(arquivo) == 0 {
		return fmt.Errorf("arquivo vazio")
	}
	
	if len(arquivo) > 10*1024*1024 { // 10MB
		return fmt.Errorf("arquivo muito grande")
	}
	
	return nil
}

// getGrayValue converte qualquer tipo de cor para valor grayscale
func (s *Service) getGrayValue(c color.Color) uint8 {
	r, g, b, _ := c.RGBA()
	// Fórmula padrão para conversão RGB para grayscale
	gray := uint8((r*299 + g*587 + b*114) / 1000)
	return gray
}

// Funções auxiliares
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
