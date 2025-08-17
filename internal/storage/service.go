package storage

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
)

type Service struct {
	uploadDir string
	logger    *logrus.Logger
}

func NewService(uploadDir string, logger *logrus.Logger) *Service {
	// Criar diretório de upload se não existir
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		logger.Errorf("Erro ao criar diretório de upload: %v", err)
	}
	
	return &Service{
		uploadDir: uploadDir,
		logger:    logger,
	}
}

// SalvarArquivo salva um arquivo enviado via multipart
func (s *Service) SalvarArquivo(file *multipart.FileHeader) (string, error) {
	// Validar arquivo
	if err := s.validarArquivo(file); err != nil {
		return "", err
	}
	
	// Gerar nome único para o arquivo
	extensao := filepath.Ext(file.Filename)
	nomeArquivo := fmt.Sprintf("%s_%d%s", 
		strings.TrimSuffix(filepath.Base(file.Filename), extensao),
		time.Now().Unix(),
		extensao)
	
	caminhoCompleto := filepath.Join(s.uploadDir, nomeArquivo)
	
	// Abrir arquivo fonte
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("erro ao abrir arquivo: %v", err)
	}
	defer src.Close()
	
	// Criar arquivo destino
	dst, err := os.Create(caminhoCompleto)
	if err != nil {
		return "", fmt.Errorf("erro ao criar arquivo: %v", err)
	}
	defer dst.Close()
	
	// Copiar conteúdo
	if _, err = io.Copy(dst, src); err != nil {
		return "", fmt.Errorf("erro ao copiar arquivo: %v", err)
	}
	
	s.logger.Infof("Arquivo salvo: %s", caminhoCompleto)
	return nomeArquivo, nil
}

// LerArquivo lê um arquivo do storage
func (s *Service) LerArquivo(nomeArquivo string) ([]byte, error) {
	caminhoCompleto := filepath.Join(s.uploadDir, nomeArquivo)
	
	// Verificar se arquivo existe
	if _, err := os.Stat(caminhoCompleto); os.IsNotExist(err) {
		return nil, fmt.Errorf("arquivo não encontrado: %s", nomeArquivo)
	}
	
	// Ler arquivo
	conteudo, err := os.ReadFile(caminhoCompleto)
	if err != nil {
		return nil, fmt.Errorf("erro ao ler arquivo: %v", err)
	}
	
	return conteudo, nil
}

// ExcluirArquivo remove um arquivo do storage
func (s *Service) ExcluirArquivo(nomeArquivo string) error {
	caminhoCompleto := filepath.Join(s.uploadDir, nomeArquivo)
	
	if err := os.Remove(caminhoCompleto); err != nil {
		return fmt.Errorf("erro ao excluir arquivo: %v", err)
	}
	
	s.logger.Infof("Arquivo excluído: %s", nomeArquivo)
	return nil
}

// ListarArquivos retorna lista de arquivos no storage
func (s *Service) ListarArquivos() ([]string, error) {
	var arquivos []string
	
	entries, err := os.ReadDir(s.uploadDir)
	if err != nil {
		return nil, fmt.Errorf("erro ao ler diretório: %v", err)
	}
	
	for _, entry := range entries {
		if !entry.IsDir() {
			arquivos = append(arquivos, entry.Name())
		}
	}
	
	return arquivos, nil
}

// validarArquivo valida se o arquivo é aceitável
func (s *Service) validarArquivo(file *multipart.FileHeader) error {
	// Verificar tamanho
	if file.Size == 0 {
		return fmt.Errorf("arquivo vazio")
	}
	
	if file.Size > 10*1024*1024 { // 10MB
		return fmt.Errorf("arquivo muito grande (máximo 10MB)")
	}
	
	// Verificar extensão
	extensao := strings.ToLower(filepath.Ext(file.Filename))
	extensoesPermitidas := []string{".jpg", ".jpeg", ".png", ".pdf"}
	
	permitido := false
	for _, ext := range extensoesPermitidas {
		if extensao == ext {
			permitido = true
			break
		}
	}
	
	if !permitido {
		return fmt.Errorf("tipo de arquivo não suportado. Use: %v", extensoesPermitidas)
	}
	
	return nil
}

// ObterInformacoesArquivo retorna informações sobre um arquivo
func (s *Service) ObterInformacoesArquivo(nomeArquivo string) (*ArquivoInfo, error) {
	caminhoCompleto := filepath.Join(s.uploadDir, nomeArquivo)
	
	info, err := os.Stat(caminhoCompleto)
	if err != nil {
		return nil, fmt.Errorf("erro ao obter informações do arquivo: %v", err)
	}
	
	return &ArquivoInfo{
		Nome:         nomeArquivo,
		Tamanho:      info.Size(),
		DataCriacao:  info.ModTime(),
		Permissoes:   info.Mode().String(),
	}, nil
}

// ArquivoInfo representa informações sobre um arquivo
type ArquivoInfo struct {
	Nome         string    `json:"nome"`
	Tamanho      int64     `json:"tamanho"`
	DataCriacao  time.Time `json:"data_criacao"`
	Permissoes   string    `json:"permissoes"`
}
