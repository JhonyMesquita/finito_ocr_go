package ocr

import (
	"time"
)

// ProcessInfo representa informações sobre um processo de processamento
type ProcessInfo struct {
	ID            string
	Status        string
	Progresso     int
	Mensagem      string
	DataInicio    time.Time
	DataFim       *time.Time
	TextoBruto    string
}
