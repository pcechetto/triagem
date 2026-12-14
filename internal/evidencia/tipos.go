// Package evidencia define o pacote de evidências gerado por uma coleta.
// É a fonte única de dados para evidencias.json e resumo.md. Contém apenas
// fatos observados; nenhuma interpretação ou diagnóstico.
package evidencia

import (
	"fmt"
	"time"
)

// SchemaVersion muda quando o formato de evidencias.json quebra compatibilidade.
const SchemaVersion = 1

// Pacote é o resultado de uma coleta. Todos os horários estão em UTC.
type Pacote struct {
	SchemaVersion  int       `json:"schemaVersion"`
	Tipo           string    `json:"tipo"` // "pod" ou "node"
	Alvo           string    `json:"alvo"`
	ColetadoEm     time.Time `json:"coletadoEm"`
	Contexto       string    `json:"contexto,omitempty"`
	VersaoCluster  string    `json:"versaoCluster,omitempty"`
	VersaoCLI      string    `json:"versaoCli,omitempty"`
	Pod            *Pod      `json:"pod,omitempty"`
	No             *No       `json:"no,omitempty"`
	Eventos        []Evento  `json:"eventos"`
	Logs           []Log     `json:"logs,omitempty"`
	Lacunas        []string  `json:"lacunas"`
	ArquivosBrutos []string  `json:"arquivosBrutos"`

	// Arquivos brutos a gravar em bruto/, na ordem em que foram coletados.
	Arquivos []Arquivo `json:"-"`
}

// Arquivo é um artefato bruto; Nome é relativo ao diretório bruto/.
type Arquivo struct {
	Nome     string
	Conteudo []byte
}

// NovoPacote cria um pacote vazio com horário de coleta normalizado para UTC.
func NovoPacote(tipo, alvo string, coletadoEm time.Time) *Pacote {
	return &Pacote{
		SchemaVersion: SchemaVersion,
		Tipo:          tipo,
		Alvo:          alvo,
		ColetadoEm:    coletadoEm.UTC().Truncate(time.Second),
		Eventos:       []Evento{},
		Lacunas:       []string{},
	}
}

// Lacuna registra algo que não pôde ser coletado. Lacuna não é erro fatal.
func (p *Pacote) Lacuna(formato string, args ...any) {
	p.Lacunas = append(p.Lacunas, fmt.Sprintf(formato, args...))
}

// AdicionarArquivo guarda um artefato bruto e registra seu caminho no JSON.
func (p *Pacote) AdicionarArquivo(nome string, conteudo []byte) {
	p.Arquivos = append(p.Arquivos, Arquivo{Nome: nome, Conteudo: conteudo})
	p.ArquivosBrutos = append(p.ArquivosBrutos, "bruto/"+nome)
}

type Pod struct {
	Namespace  string       `json:"namespace"`
	Nome       string       `json:"nome"`
	UID        string       `json:"uid"`
	Fase       string       `json:"fase"`
	Reason     string       `json:"reason,omitempty"`
	Message    string       `json:"message,omitempty"`
	Prontos    string       `json:"prontos"` // containers regulares prontos, ex.: "1/2"
	NomeNo     string       `json:"no,omitempty"`
	QoS        string       `json:"qos,omitempty"`
	CriadoEm   time.Time    `json:"criadoEm"`
	Owners     []Owner      `json:"owners,omitempty"` // do mais próximo ao mais distante
	Condicoes  []Condicao   `json:"condicoes"`
	Containers []Container  `json:"containers"`
	Metricas   *MetricasPod `json:"metricas,omitempty"`
}

type Owner struct {
	Tipo    string `json:"tipo"`
	Nome    string `json:"nome"`
	Detalhe string `json:"detalhe,omitempty"`
}

type Condicao struct {
	Tipo            string     `json:"tipo"`
	Status          string     `json:"status"`
	Reason          string     `json:"reason,omitempty"`
	Message         string     `json:"message,omitempty"`
	UltimaTransicao *time.Time `json:"ultimaTransicao,omitempty"`
}

type Container struct {
	Nome          string            `json:"nome"`
	Init          bool              `json:"init,omitempty"`
	Imagem        string            `json:"imagem"`
	Ready         bool              `json:"ready"`
	RestartCount  int32             `json:"restartCount"`
	Estado        Estado            `json:"estado"`
	UltimoTermino *Termino          `json:"ultimoTermino,omitempty"` // lastState.terminated
	Requests      map[string]string `json:"requests,omitempty"`
	Limits        map[string]string `json:"limits,omitempty"`
}

// Estado espelha containerStatus.state. Tipo: running, waiting, terminated ou sem-status.
type Estado struct {
	Tipo       string     `json:"tipo"`
	Reason     string     `json:"reason,omitempty"`
	Message    string     `json:"message,omitempty"`
	IniciadoEm *time.Time `json:"iniciadoEm,omitempty"`
	Termino    *Termino   `json:"termino,omitempty"`
}

type Termino struct {
	Reason       string     `json:"reason,omitempty"`
	Message      string     `json:"message,omitempty"`
	ExitCode     int32      `json:"exitCode"`
	Signal       int32      `json:"signal,omitempty"`
	IniciadoEm   *time.Time `json:"iniciadoEm,omitempty"`
	FinalizadoEm *time.Time `json:"finalizadoEm,omitempty"`
}

type Evento struct {
	Objeto   string     `json:"objeto"` // ex.: Pod/nome, ReplicaSet/nome, Node/nome
	Tipo     string     `json:"tipo"`   // Normal ou Warning
	Reason   string     `json:"reason"`
	Message  string     `json:"message"`
	Origem   string     `json:"origem,omitempty"`
	Contagem int32      `json:"contagem"`
	Primeiro *time.Time `json:"primeiro,omitempty"`
	Ultimo   *time.Time `json:"ultimo,omitempty"`
}

// Quando devolve o horário mais recente conhecido do evento.
func (e Evento) Quando() time.Time {
	if e.Ultimo != nil {
		return *e.Ultimo
	}
	if e.Primeiro != nil {
		return *e.Primeiro
	}
	return time.Time{}
}

type Log struct {
	Container string   `json:"container"`
	Previous  bool     `json:"previous"`
	Arquivo   string   `json:"arquivo"`
	Bytes     int      `json:"bytes"`
	Trecho    []string `json:"trecho"` // últimas linhas, para o resumo
}

type No struct {
	Nome          string            `json:"nome"`
	Unschedulable bool              `json:"unschedulable,omitempty"`
	Condicoes     []Condicao        `json:"condicoes"`
	Capacidade    map[string]string `json:"capacidade,omitempty"`
	Alocavel      map[string]string `json:"alocavel,omitempty"`
	Taints        []string          `json:"taints,omitempty"`
	Alocacao      []Alocacao        `json:"alocacao,omitempty"`
	Pods          []PodDoNo         `json:"pods,omitempty"` // ordenados por restarts, decrescente
	Metricas      *MetricasNo       `json:"metricas,omitempty"`
}

// Alocacao compara a soma de requests e limits dos pods não terminados com o allocatable.
type Alocacao struct {
	Recurso     string  `json:"recurso"`
	Alocavel    string  `json:"alocavel"`
	Requests    string  `json:"requests"`
	PctRequests float64 `json:"pctRequests"`
	Limits      string  `json:"limits,omitempty"`
	PctLimits   float64 `json:"pctLimits,omitempty"`
}

type PodDoNo struct {
	Namespace     string `json:"namespace"`
	Nome          string `json:"nome"`
	Fase          string `json:"fase"`
	Prontos       string `json:"prontos"`
	Restarts      int32  `json:"restarts"`
	ReasonRecente string `json:"reasonRecente,omitempty"`
}

type MetricasPod struct {
	Timestamp  time.Time                    `json:"timestamp"`
	Janela     string                       `json:"janela,omitempty"`
	Containers map[string]map[string]string `json:"containers"` // container -> recurso -> uso
}

type MetricasNo struct {
	Timestamp time.Time         `json:"timestamp"`
	Janela    string            `json:"janela,omitempty"`
	Uso       map[string]string `json:"uso"`
}
