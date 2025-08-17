// Exemplo de integração do NestJS com a API OCR Go
// Este arquivo demonstra como o NestJS pode consumir a API OCR

import { Injectable, HttpService } from '@nestjs/common';
import { ConfigService } from '@nestjs/config';

interface OCRResponse {
  id: string;
  status: string;
  mensagem: string;
  data_processamento: string;
}

interface OCRStatus {
  id: string;
  status: string;
  progresso: number;
  mensagem: string;
  data_processamento: string;
  texto_bruto?: string;
}

interface CupomEstruturado {
  cnpj: string;
  razaoSocial: string;
  dataEmissao: Date;
  horaEmissao: string;
  numeroCupom: string;
  itens: Array<{
    descricao: string;
    quantidade: number;
    valorUnitario: number;
    valorTotal: number;
  }>;
  total: number;
  formasPagamento: Array<{
    tipo: string;
    valor: number;
  }>;
  codigoBarras?: string;
}

@Injectable()
export class OCRService {
  private readonly ocrApiUrl: string;

  constructor(
    private readonly httpService: HttpService,
    private readonly configService: ConfigService,
  ) {
    this.ocrApiUrl = this.configService.get<string>('OCR_API_URL', 'http://localhost:8080');
  }

  /**
   * Processa uma imagem de cupom fiscal enviando para a API Go
   */
  async processarCupom(imageFile: Express.Multer.File): Promise<CupomEstruturado> {
    try {
      // 1. Enviar imagem para a API Go
      const processId = await this.enviarImagemParaOCR(imageFile);
      
      // 2. Aguardar processamento e obter resultado
      const textoBruto = await this.aguardarProcessamentoOCR(processId);
      
      // 3. Processar texto bruto com regex/NLP
      const cupomEstruturado = this.parsearCupom(textoBruto);
      
      return cupomEstruturado;
    } catch (error) {
      throw new Error(`Erro ao processar cupom: ${error.message}`);
    }
  }

  /**
   * Envia imagem para a API OCR Go
   */
  private async enviarImagemParaOCR(imageFile: Express.Multer.File): Promise<string> {
    const formData = new FormData();
    formData.append('arquivo', imageFile.buffer, imageFile.originalname);

    const response = await this.httpService.post(
      `${this.ocrApiUrl}/api/v1/ocr/cupom`,
      formData,
      {
        headers: {
          'Content-Type': 'multipart/form-data',
        },
      }
    ).toPromise();

    if (response.data.status !== 'processando') {
      throw new Error('Falha ao iniciar processamento OCR');
    }

    return response.data.id;
  }

  /**
   * Aguarda o processamento OCR e retorna o texto bruto
   */
  private async aguardarProcessamentoOCR(processId: string): Promise<string> {
    const maxTentativas = 60; // 60 segundos
    let tentativas = 0;

    while (tentativas < maxTentativas) {
      const status = await this.consultarStatusOCR(processId);

      if (status.status === 'concluido') {
        if (!status.texto_bruto) {
          throw new Error('Processamento concluído mas sem texto extraído');
        }
        return status.texto_bruto;
      }

      if (status.status === 'erro') {
        throw new Error(`Erro no processamento OCR: ${status.mensagem}`);
      }

      // Aguardar 1 segundo antes da próxima consulta
      await new Promise(resolve => setTimeout(resolve, 1000));
      tentativas++;
    }

    throw new Error('Timeout no processamento OCR');
  }

  /**
   * Consulta o status de um processamento OCR
   */
  private async consultarStatusOCR(processId: string): Promise<OCRStatus> {
    const response = await this.httpService.get(
      `${this.ocrApiUrl}/api/v1/ocr/status/${processId}`
    ).toPromise();

    return response.data;
  }

  /**
   * Parseia o texto bruto do OCR para estruturar os dados do cupom
   */
  private parsearCupom(textoBruto: string): CupomEstruturado {
    const linhas = textoBruto.split('\n').map(linha => linha.trim());
    
    const cupom: CupomEstruturado = {
      cnpj: '',
      razaoSocial: '',
      dataEmissao: new Date(),
      horaEmissao: '',
      numeroCupom: '',
      itens: [],
      total: 0,
      formasPagamento: [],
    };

    // Extrair CNPJ
    const cnpjMatch = textoBruto.match(/CNPJ:\s*([\d\.\/\-]+)/);
    if (cnpjMatch) {
      cupom.cnpj = cnpjMatch[1];
    }

    // Extrair razão social
    const razaoMatch = textoBruto.match(/^([A-Z\s]+LTDA|S\.A\.|ME|EPP)/m);
    if (razaoMatch) {
      cupom.razaoSocial = razaoMatch[1];
    }

    // Extrair data
    const dataMatch = textoBruto.match(/Data:\s*(\d{2}\/\d{2}\/\d{4})/);
    if (dataMatch) {
      const [dia, mes, ano] = dataMatch[1].split('/');
      cupom.dataEmissao = new Date(parseInt(ano), parseInt(mes) - 1, parseInt(dia));
    }

    // Extrair hora
    const horaMatch = textoBruto.match(/Hora:\s*(\d{2}:\d{2}:\d{2})/);
    if (horaMatch) {
      cupom.horaEmissao = horaMatch[1];
    }

    // Extrair número do cupom
    const cupomMatch = textoBruto.match(/Cupom:\s*(\d+)/);
    if (cupomMatch) {
      cupom.numeroCupom = cupomMatch[1];
    }

    // Extrair itens
    const itemRegex = /(\d+)\.\s*(.+?)\s*-\s*Qtd:\s*(\d+)\s*-\s*R\$\s*([\d,]+\.?\d*)\s*-\s*Total:\s*R\$\s*([\d,]+\.?\d*)/g;
    let itemMatch;
    while ((itemMatch = itemRegex.exec(textoBruto)) !== null) {
      cupom.itens.push({
        descricao: itemMatch[2].trim(),
        quantidade: parseInt(itemMatch[3]),
        valorUnitario: parseFloat(itemMatch[4].replace(',', '.')),
        valorTotal: parseFloat(itemMatch[5].replace(',', '.')),
      });
    }

    // Extrair total
    const totalMatch = textoBruto.match(/Total:\s*R\$\s*([\d,]+\.?\d*)/);
    if (totalMatch) {
      cupom.total = parseFloat(totalMatch[1].replace(',', '.'));
    }

    // Extrair formas de pagamento
    const pagamentoRegex = /Forma de Pagamento:\s*([A-Z]+)/g;
    let pagamentoMatch;
    while ((pagamentoMatch = pagamentoRegex.exec(textoBruto)) !== null) {
      cupom.formasPagamento.push({
        tipo: pagamentoMatch[1].toLowerCase(),
        valor: cupom.total, // Assumindo que é o valor total
      });
    }

    // Extrair código de barras
    const codigoMatch = textoBruto.match(/Código de Barras:\s*(\d+)/);
    if (codigoMatch) {
      cupom.codigoBarras = codigoMatch[1];
    }

    return cupom;
  }

  /**
   * Verifica se a API OCR está funcionando
   */
  async verificarSaude(): Promise<boolean> {
    try {
      const response = await this.httpService.get(
        `${this.ocrApiUrl}/health`
      ).toPromise();
      
      return response.status === 200;
    } catch {
      return false;
    }
  }
}

// Exemplo de uso no controller
@Controller('ocr')
export class OCRController {
  constructor(private readonly ocrService: OCRService) {}

  @Post('cupom')
  @UseInterceptors(FileInterceptor('arquivo'))
  async processarCupom(@UploadedFile() file: Express.Multer.File) {
    const cupomEstruturado = await this.ocrService.processarCupom(file);
    
    // Aqui você salvaria no banco de dados
    // await this.cupomRepository.save(cupomEstruturado);
    
    return {
      success: true,
      data: cupomEstruturado,
      message: 'Cupom processado com sucesso',
    };
  }

  @Get('health')
  async verificarSaude() {
    const saudavel = await this.ocrService.verificarSaude();
    
    return {
      saudavel,
      timestamp: new Date().toISOString(),
    };
  }
}
