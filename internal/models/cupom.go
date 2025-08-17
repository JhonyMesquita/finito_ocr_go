package models

import (
	"time"
)

// CupomFiscal representa os dados extraídos de um cupom fiscal
type CupomFiscal struct {
	ID            string    `json:"id" bson:"_id,omitempty"`
	DataProcessamento time.Time `json:"data_processamento" bson:"data_processamento"`
	Status        string    `json:"status" bson:"status"`
	
	// Dados da empresa
	CNPJ          string    `json:"cnpj,omitempty" bson:"cnpj,omitempty"`
	RazaoSocial   string    `json:"razao_social,omitempty" bson:"razao_social,omitempty"`
	Endereco      string    `json:"endereco,omitempty" bson:"endereco,omitempty"`
	
	// Dados do cupom
	DataEmissao   time.Time `json:"data_emissao,omitempty" bson:"data_emissao,omitempty"`
	HoraEmissao  string    `json:"hora_emissao,omitempty" bson:"hora_emissao,omitempty"`
	NumeroCupom  string    `json:"numero_cupom,omitempty" bson:"numero_cupom,omitempty"`
	
	// Itens
	Itens         []Item    `json:"itens,omitempty" bson:"itens,omitempty"`
	
	// Totais
	SubTotal      float64   `json:"sub_total,omitempty" bson:"sub_total,omitempty"`
	Desconto      float64   `json:"desconto,omitempty" bson:"desconto,omitempty"`
	Total         float64   `json:"total,omitempty" bson:"total,omitempty"`
	
	// Impostos
	ICMS          float64   `json:"icms,omitempty" bson:"icms,omitempty"`
	PIS           float64   `json:"pis,omitempty" bson:"pis,omitempty"`
	COFINS        float64   `json:"cofins,omitempty" bson:"cofins,omitempty"`
	
	// Formas de pagamento
	FormasPagamento []FormaPagamento `json:"formas_pagamento,omitempty" bson:"formas_pagamento,omitempty"`
	
	// Código de barras
	CodigoBarras  string    `json:"codigo_barras,omitempty" bson:"codigo_barras,omitempty"`
	
	// Metadados
	Confianca     float64   `json:"confianca,omitempty" bson:"confianca,omitempty"`
	TextoBruto    string    `json:"texto_bruto,omitempty" bson:"texto_bruto,omitempty"`
	ArquivoOrigem string    `json:"arquivo_origem,omitempty" bson:"arquivo_origem,omitempty"`
}

// Item representa um item individual do cupom
type Item struct {
	Codigo        string  `json:"codigo,omitempty" bson:"codigo,omitempty"`
	Descricao     string  `json:"descricao,omitempty" bson:"descricao,omitempty"`
	Quantidade    float64 `json:"quantidade,omitempty" bson:"quantidade,omitempty"`
	Unidade       string  `json:"unidade,omitempty" bson:"unidade,omitempty"`
	ValorUnitario float64 `json:"valor_unitario,omitempty" bson:"valor_unitario,omitempty"`
	ValorTotal    float64 `json:"valor_total,omitempty" bson:"valor_total,omitempty"`
}

// FormaPagamento representa uma forma de pagamento
type FormaPagamento struct {
	Tipo          string  `json:"tipo,omitempty" bson:"tipo,omitempty"`
	Valor         float64 `json:"valor,omitempty" bson:"valor,omitempty"`
}

// Status do processamento
const (
	StatusPendente    = "pendente"
	StatusProcessando = "processando"
	StatusConcluido   = "concluido"
	StatusErro        = "erro"
)

// RequestOCR representa a requisição para processar um cupom
type RequestOCR struct {
	Arquivo []byte `json:"arquivo" binding:"required"`
}

// ResponseOCR representa a resposta do processamento OCR
type ResponseOCR struct {
	ID            string    `json:"id"`
	Status        string    `json:"status"`
	Mensagem      string    `json:"mensagem,omitempty"`
	DataProcessamento time.Time `json:"data_processamento"`
}

// StatusResponse representa a resposta de status
type StatusResponse struct {
	ID            string    `json:"id"`
	Status        string    `json:"status"`
	Progresso     int       `json:"progresso"`
	Mensagem      string    `json:"mensagem,omitempty"`
	DataProcessamento time.Time `json:"data_processamento"`
	DataConclusao *time.Time `json:"data_conclusao,omitempty"`
	TextoBruto    string    `json:"texto_bruto,omitempty"`
}

// ResultadoOCR representa o resultado final do OCR (texto bruto)
type ResultadoOCR struct {
	ID            string    `json:"id"`
	Status        string    `json:"status"`
	TextoBruto    string    `json:"texto_bruto"`
	DataProcessamento time.Time `json:"data_processamento"`
	ArquivoOrigem string    `json:"arquivo_origem"`
}
