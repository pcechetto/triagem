// Package evidencia define o pacote de evidências gerado por uma coleta.
// É a fonte única de dados para evidencias.json e resumo.md. Contém apenas
// fatos observados; nenhuma interpretação ou diagnóstico.
package evidencia

import (
	"fmt"
	"time"
)

// SchemaVersion muda quando o formato de evidencias.json quebra compatibilidade.
const SchemaVersion = 2

// Pacote é o resultado de uma coleta. Todos os horários estão em UTC.
type Pacote struct {
	SchemaVersion   int         `json:"schemaVersion"`
	Tipo            string      `json:"tipo"` // "pod", "deploy" ou "node"
	Alvo            string      `json:"alvo"`
	ColetadoEm      time.Time   `json:"coletadoEm"`
	Contexto        string      `json:"contexto,omitempty"`
	VersaoCluster   string      `json:"versaoCluster,omitempty"`
	VersaoCLI       string      `json:"versaoCli,omitempty"`
	Resolucao       *Resolucao  `json:"resolucao,omitempty"`
	Parametros      *Parametros `json:"parametros,omitempty"`
	Notas           []string    `json:"notas,omitempty"`
	FatosPrincipais []Fato      `json:"fatosPrincipais"`
	Pod             *Pod        `json:"pod,omitempty"`
	Deployment      *Deployment `json:"deployment,omitempty"`
	No              *No         `json:"no,omitempty"`
	Eventos         []Evento    `json:"eventos"`
	Logs            []Log       `json:"logs,omitempty"`
	Lacunas         []string    `json:"lacunas"`
	ArquivosBrutos  []string    `json:"arquivosBrutos"`
	SubpacotesDirs  []string    `json:"subpacotes,omitempty"`

	// Arquivos brutos a gravar em bruto/, na ordem em que foram coletados.
	Arquivos []Arquivo `json:"-"`
	// Pacotes filhos (ex.: um por pod de um deployment), gravados em Dir.
	Subpacotes []Subpacote `json:"-"`
}

// Fato é uma seleção do que já está no pacote (término anormal, condição ruim,
// evento Warning agregado), posta no topo para o leitor. Não é diagnóstico.
type Fato struct {
	Categoria string     `json:"categoria"` // container, pod, deployment, no, evento, log
	Texto     string     `json:"texto"`
	Quando    *time.Time `json:"quando,omitempty"`
}

// Parametros registra os limites da coleta, para o leitor saber o que pode faltar.
type Parametros struct {
	TailLinhas   int64  `json:"tailLinhas"`
	LimiteBytes  int64  `json:"limiteBytesLog"`
	LinhasTrecho int    `json:"linhasTrecho"`
	MaxPods      int    `json:"maxPods,omitempty"`
	Acesso       string `json:"acesso"`
}

type Subpacote struct {
	Dir    string // relativo ao pacote pai, ex.: pods/<pod>
	Pacote *Pacote
}

// Resolucao registra como a entrada (ex.: texto da trigger) virou o alvo coletado.
type Resolucao struct {
	Entrada   string   `json:"entrada"`
	Resolvido string   `json:"resolvido"`
	Caminho   []string `json:"caminho"`
}

// AdicionarSubpacote anexa um pacote filho a ser gravado em dir.
func (p *Pacote) AdicionarSubpacote(dir string, sp *Pacote) {
	p.Subpacotes = append(p.Subpacotes, Subpacote{Dir: dir, Pacote: sp})
	p.SubpacotesDirs = append(p.SubpacotesDirs, dir)
}

type Deployment struct {
	Namespace        string             `json:"namespace"`
	Nome             string             `json:"nome"`
	UID              string             `json:"uid"`
	Revisao          string             `json:"revisao,omitempty"`
	Estrategia       string             `json:"estrategia,omitempty"`
	CriadoEm         time.Time          `json:"criadoEm"`
	Desejadas        int32              `json:"desejadas"`
	Prontas          int32              `json:"prontas"`
	Atualizadas      int32              `json:"atualizadas"`
	Disponiveis      int32              `json:"disponiveis"`
	Indisponiveis    int32              `json:"indisponiveis"`
	Condicoes        []Condicao         `json:"condicoes"`
	ReplicaSets      []ReplicaSetResumo `json:"replicaSets"` // revisão mais recente primeiro
	PodsTotal        int                `json:"podsTotal"`
	CriterioPods     string             `json:"criterioPods"`
	PodsSelecionados []PodDoNo          `json:"podsSelecionados"`
}

type ReplicaSetResumo struct {
	Nome      string    `json:"nome"`
	Revisao   string    `json:"revisao,omitempty"`
	Atual     bool      `json:"atual"`
	Imagens   []string  `json:"imagens"`
	Desejadas int32     `json:"desejadas"`
	Prontas   int32     `json:"prontas"`
	CriadoEm  time.Time `json:"criadoEm"`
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
	Tipo     string     `json:"tipo"`
	Nome     string     `json:"nome"`
	Detalhe  string     `json:"detalhe,omitempty"`
	Revisao  string     `json:"revisao,omitempty"`
	Imagens  []string   `json:"imagens,omitempty"`
	CriadoEm *time.Time `json:"criadoEm,omitempty"`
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
	ImagemID      string            `json:"imagemId,omitempty"` // digest efetivamente em execução
	Ready         bool              `json:"ready"`
	RestartCount  int32             `json:"restartCount"`
	Estado        Estado            `json:"estado"`
	UltimoTermino *Termino          `json:"ultimoTermino,omitempty"` // lastState.terminated
	Requests      map[string]string `json:"requests,omitempty"`
	Limits        map[string]string `json:"limits,omitempty"`
	Probes        []Probe           `json:"probes,omitempty"`
	Env           []EnvRef          `json:"env,omitempty"`     // nomes e fontes; valores nunca
	ObsLogs       string            `json:"obsLogs,omitempty"` // ex.: nunca iniciou, log vazio
}

type Probe struct {
	Tipo             string `json:"tipo"` // liveness, readiness, startup
	Acao             string `json:"acao"` // ex.: httpGet :80/healthz, exec cat /tmp/pronto
	InitialDelay     int32  `json:"initialDelaySeconds"`
	Periodo          int32  `json:"periodSeconds"`
	Timeout          int32  `json:"timeoutSeconds"`
	SuccessThreshold int32  `json:"successThreshold"`
	FailureThreshold int32  `json:"failureThreshold"`
}

type EnvRef struct {
	Nome  string `json:"nome"`
	Fonte string `json:"fonte"` // literal (redigido), secret <nome>/<chave>, configMap ..., fieldRef ...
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
	Linhas    int      `json:"linhas"`
	Trecho    []string `json:"trecho"`          // últimas linhas, repetidas condensadas
	Erros     []string `json:"erros,omitempty"` // linhas de erro fora do trecho, "L<n>: texto"
	// IgualAoAnterior: o trecho atual repete o da execução anterior (ignorando
	// horários) e foi omitido; comum em reinício em loop.
	IgualAoAnterior bool `json:"igualAoAnterior,omitempty"`
}

type No struct {
	Nome          string            `json:"nome"`
	Unschedulable bool              `json:"unschedulable,omitempty"`
	Condicoes     []Condicao        `json:"condicoes"`
	Capacidade    map[string]string `json:"capacidade,omitempty"`
	Alocavel      map[string]string `json:"alocavel,omitempty"`
	Taints        []string          `json:"taints,omitempty"`
	Info          *NodeInfo         `json:"info,omitempty"`
	Alocacao      []Alocacao        `json:"alocacao,omitempty"`
	Pods          []PodDoNo         `json:"pods,omitempty"` // ordenados por restarts, decrescente
	CriterioPods  string            `json:"criterioPods,omitempty"`
	PodsOmitidos  int               `json:"podsOmitidos,omitempty"`
	Metricas      *MetricasNo       `json:"metricas,omitempty"`
}

type NodeInfo struct {
	Kernel      string `json:"kernel,omitempty"`
	OS          string `json:"os,omitempty"`
	Kubelet     string `json:"kubelet,omitempty"`
	Runtime     string `json:"runtime,omitempty"`
	Arquitetura string `json:"arquitetura,omitempty"`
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
	ReqMemoria    string `json:"requestMemoria,omitempty"`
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
