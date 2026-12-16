// Package evidencia define o pacote de evidências gerado por uma coleta.
// É a fonte única de dados para evidence.json e summary.md. Contém apenas
// fatos observados; nenhuma interpretação ou diagnóstico.
package evidencia

import (
	"fmt"
	"time"
)

// SchemaVersion muda quando o formato de evidence.json quebra compatibilidade.
// 3: chaves e nomes de arquivo em inglês; code em fatos, notas e lacunas.
const SchemaVersion = 3

// Pacote é o resultado de uma coleta. Todos os horários estão em UTC.
type Pacote struct {
	SchemaVersion   int         `json:"schemaVersion"`
	Tipo            string      `json:"kind"` // "pod", "deploy" ou "node"
	Alvo            string      `json:"target"`
	ColetadoEm      time.Time   `json:"collectedAt"`
	Contexto        string      `json:"context,omitempty"`
	VersaoCluster   string      `json:"clusterVersion,omitempty"`
	VersaoCLI       string      `json:"cliVersion,omitempty"`
	Resolucao       *Resolucao  `json:"resolution,omitempty"`
	Parametros      *Parametros `json:"parameters,omitempty"`
	Notas           []Item      `json:"notes,omitempty"`
	FatosPrincipais []Fato      `json:"keyFacts"`
	Pod             *Pod        `json:"pod,omitempty"`
	Deployment      *Deployment `json:"deployment,omitempty"`
	No              *No         `json:"node,omitempty"`
	Eventos         []Evento    `json:"events"`
	Logs            []Log       `json:"logs,omitempty"`
	Lacunas         []Item      `json:"gaps"`
	ArquivosBrutos  []string    `json:"rawFiles"`
	SubpacotesDirs  []string    `json:"subpackages,omitempty"`

	// Arquivos brutos a gravar em raw/, na ordem em que foram coletados.
	Arquivos []Arquivo `json:"-"`
	// Pacotes filhos (ex.: um por pod de um deployment), gravados em Dir.
	Subpacotes []Subpacote `json:"-"`
}

// Fato é uma seleção do que já está no pacote (término anormal, condição ruim,
// evento Warning agregado), posta no topo para o leitor. Não é diagnóstico.
// Code é estável (ver codigos.go): automação e regras usam Code e os campos
// estruturados; Texto é para leitura e pode mudar de redação ou idioma.
type Fato struct {
	Code      string     `json:"code"`
	Categoria string     `json:"category"`            // container, pod, deployment, node, event, log
	Object    string     `json:"object,omitempty"`    // Kind/nome, ex.: Pod/api-1, Node/n1
	Container string     `json:"container,omitempty"` // fatos de container e de log
	Condition string     `json:"condition,omitempty"` // tipo da condição, ex.: Ready
	Reason    string     `json:"reason,omitempty"`    // reason do Kubernetes, ex.: OOMKilled
	Texto     string     `json:"text"`
	Quando    *time.Time `json:"at,omitempty"`
}

// Item é uma nota ou lacuna: código estável mais texto para leitura.
type Item struct {
	Code  string `json:"code"`
	Texto string `json:"text"`
}

// Parametros registra os limites da coleta, para o leitor saber o que pode faltar.
type Parametros struct {
	TailLinhas   int64  `json:"tailLines"`
	LimiteBytes  int64  `json:"logByteLimit"`
	LinhasTrecho int    `json:"excerptLines"`
	MaxPods      int    `json:"maxPods,omitempty"`
	Acesso       string `json:"access"`
}

type Subpacote struct {
	Dir    string // relativo ao pacote pai, ex.: pods/<pod>
	Pacote *Pacote
}

// Resolucao registra como a entrada (ex.: texto da trigger) virou o alvo coletado.
type Resolucao struct {
	Entrada   string   `json:"input"`
	Resolvido string   `json:"resolved"`
	Caminho   []string `json:"steps"`
}

// AdicionarSubpacote anexa um pacote filho a ser gravado em dir.
func (p *Pacote) AdicionarSubpacote(dir string, sp *Pacote) {
	p.Subpacotes = append(p.Subpacotes, Subpacote{Dir: dir, Pacote: sp})
	p.SubpacotesDirs = append(p.SubpacotesDirs, dir)
}

type Deployment struct {
	Namespace        string             `json:"namespace"`
	Nome             string             `json:"name"`
	UID              string             `json:"uid"`
	Revisao          string             `json:"revision,omitempty"`
	Estrategia       string             `json:"strategy,omitempty"`
	CriadoEm         time.Time          `json:"createdAt"`
	Desejadas        int32              `json:"desired"`
	Prontas          int32              `json:"ready"`
	Atualizadas      int32              `json:"updated"`
	Disponiveis      int32              `json:"available"`
	Indisponiveis    int32              `json:"unavailable"`
	Condicoes        []Condicao         `json:"conditions"`
	ReplicaSets      []ReplicaSetResumo `json:"replicaSets"` // revisão mais recente primeiro
	PodsTotal        int                `json:"podsTotal"`
	CriterioPods     string             `json:"podSelection"`
	PodsSelecionados []PodDoNo          `json:"selectedPods"`
}

type ReplicaSetResumo struct {
	Nome      string    `json:"name"`
	Revisao   string    `json:"revision,omitempty"`
	Atual     bool      `json:"current"`
	Imagens   []string  `json:"images"`
	Desejadas int32     `json:"desired"`
	Prontas   int32     `json:"ready"`
	CriadoEm  time.Time `json:"createdAt"`
}

// Arquivo é um artefato bruto; Nome é relativo ao diretório raw/.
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
		Lacunas:       []Item{},
	}
}

// Lacuna registra algo que não pôde ser coletado. Lacuna não é erro fatal.
// code é uma das constantes Lacuna* de codigos.go.
func (p *Pacote) Lacuna(code, formato string, args ...any) {
	p.Lacunas = append(p.Lacunas, Item{Code: code, Texto: fmt.Sprintf(formato, args...)})
}

// TemLacuna informa se já há uma lacuna com o código.
func (p *Pacote) TemLacuna(code string) bool {
	for _, l := range p.Lacunas {
		if l.Code == code {
			return true
		}
	}
	return false
}

// AdicionarArquivo guarda um artefato bruto e registra seu caminho no JSON.
func (p *Pacote) AdicionarArquivo(nome string, conteudo []byte) {
	p.Arquivos = append(p.Arquivos, Arquivo{Nome: nome, Conteudo: conteudo})
	p.ArquivosBrutos = append(p.ArquivosBrutos, DirBruto+"/"+nome)
}

type Pod struct {
	Namespace  string       `json:"namespace"`
	Nome       string       `json:"name"`
	UID        string       `json:"uid"`
	Fase       string       `json:"phase"`
	Reason     string       `json:"reason,omitempty"`
	Message    string       `json:"message,omitempty"`
	Prontos    string       `json:"ready"` // containers regulares prontos, ex.: "1/2"
	NomeNo     string       `json:"nodeName,omitempty"`
	QoS        string       `json:"qos,omitempty"`
	CriadoEm   time.Time    `json:"createdAt"`
	Owners     []Owner      `json:"owners,omitempty"` // do mais próximo ao mais distante
	Condicoes  []Condicao   `json:"conditions"`
	Containers []Container  `json:"containers"`
	Metricas   *MetricasPod `json:"metrics,omitempty"`
}

type Owner struct {
	Tipo     string     `json:"kind"`
	Nome     string     `json:"name"`
	Detalhe  string     `json:"detail,omitempty"`
	Revisao  string     `json:"revision,omitempty"`
	Imagens  []string   `json:"images,omitempty"`
	CriadoEm *time.Time `json:"createdAt,omitempty"`
}

type Condicao struct {
	Tipo            string     `json:"type"`
	Status          string     `json:"status"`
	Reason          string     `json:"reason,omitempty"`
	Message         string     `json:"message,omitempty"`
	UltimaTransicao *time.Time `json:"lastTransition,omitempty"`
}

type Container struct {
	Nome          string            `json:"name"`
	Init          bool              `json:"init,omitempty"`
	Imagem        string            `json:"image"`
	ImagemID      string            `json:"imageId,omitempty"` // digest efetivamente em execução
	Ready         bool              `json:"ready"`
	RestartCount  int32             `json:"restartCount"`
	Estado        Estado            `json:"state"`
	UltimoTermino *Termino          `json:"lastTermination,omitempty"` // lastState.terminated
	Requests      map[string]string `json:"requests,omitempty"`
	Limits        map[string]string `json:"limits,omitempty"`
	Probes        []Probe           `json:"probes,omitempty"`
	Env           []EnvRef          `json:"env,omitempty"`     // nomes e fontes; valores nunca
	ObsLogs       string            `json:"logNote,omitempty"` // ex.: nunca iniciou, log vazio
}

type Probe struct {
	Tipo             string `json:"type"`   // liveness, readiness, startup
	Acao             string `json:"action"` // ex.: httpGet :80/healthz, exec cat /tmp/pronto
	InitialDelay     int32  `json:"initialDelaySeconds"`
	Periodo          int32  `json:"periodSeconds"`
	Timeout          int32  `json:"timeoutSeconds"`
	SuccessThreshold int32  `json:"successThreshold"`
	FailureThreshold int32  `json:"failureThreshold"`
}

type EnvRef struct {
	Nome  string `json:"name"`
	Fonte string `json:"source"` // literal (redigido), secret <nome>/<chave>, configMap ..., fieldRef ...
}

// Estado espelha containerStatus.state. Tipo: running, waiting, terminated ou unknown.
type Estado struct {
	Tipo       string     `json:"type"`
	Reason     string     `json:"reason,omitempty"`
	Message    string     `json:"message,omitempty"`
	IniciadoEm *time.Time `json:"startedAt,omitempty"`
	Termino    *Termino   `json:"termination,omitempty"`
}

type Termino struct {
	Reason       string     `json:"reason,omitempty"`
	Message      string     `json:"message,omitempty"`
	ExitCode     int32      `json:"exitCode"`
	Signal       int32      `json:"signal,omitempty"`
	IniciadoEm   *time.Time `json:"startedAt,omitempty"`
	FinalizadoEm *time.Time `json:"finishedAt,omitempty"`
}

type Evento struct {
	Objeto   string     `json:"object"` // ex.: Pod/nome, ReplicaSet/nome, Node/nome
	Tipo     string     `json:"type"`   // Normal ou Warning
	Reason   string     `json:"reason"`
	Message  string     `json:"message"`
	Origem   string     `json:"source,omitempty"`
	Contagem int32      `json:"count"`
	Primeiro *time.Time `json:"firstSeen,omitempty"`
	Ultimo   *time.Time `json:"lastSeen,omitempty"`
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
	Arquivo   string   `json:"file"`
	Bytes     int      `json:"bytes"`
	Linhas    int      `json:"lines"`
	Trecho    []string `json:"excerpt"`              // últimas linhas, repetidas condensadas
	Erros     []string `json:"errorLines,omitempty"` // linhas de erro fora do trecho, "L<n>: texto"
	// IgualAoAnterior: o trecho atual repete o da execução anterior (ignorando
	// horários) e foi omitido; comum em reinício em loop.
	IgualAoAnterior bool `json:"sameAsPrevious,omitempty"`
}

type No struct {
	Nome          string            `json:"name"`
	Unschedulable bool              `json:"unschedulable,omitempty"`
	Condicoes     []Condicao        `json:"conditions"`
	Capacidade    map[string]string `json:"capacity,omitempty"`
	Alocavel      map[string]string `json:"allocatable,omitempty"`
	Taints        []string          `json:"taints,omitempty"`
	Info          *NodeInfo         `json:"info,omitempty"`
	Alocacao      []Alocacao        `json:"allocation,omitempty"`
	Pods          []PodDoNo         `json:"pods,omitempty"` // ordenados por restarts, decrescente
	CriterioPods  string            `json:"podSelection,omitempty"`
	PodsOmitidos  int               `json:"podsOmitted,omitempty"`
	Metricas      *MetricasNo       `json:"metrics,omitempty"`
}

type NodeInfo struct {
	Kernel      string `json:"kernel,omitempty"`
	OS          string `json:"os,omitempty"`
	Kubelet     string `json:"kubelet,omitempty"`
	Runtime     string `json:"runtime,omitempty"`
	Arquitetura string `json:"architecture,omitempty"`
}

// Alocacao compara a soma de requests e limits dos pods não terminados com o allocatable.
type Alocacao struct {
	Recurso     string  `json:"resource"`
	Alocavel    string  `json:"allocatable"`
	Requests    string  `json:"requests"`
	PctRequests float64 `json:"pctRequests"`
	Limits      string  `json:"limits,omitempty"`
	PctLimits   float64 `json:"pctLimits,omitempty"`
}

type PodDoNo struct {
	Namespace     string `json:"namespace"`
	Nome          string `json:"name"`
	Fase          string `json:"phase"`
	Prontos       string `json:"ready"`
	Restarts      int32  `json:"restarts"`
	ReasonRecente string `json:"lastReason,omitempty"`
	ReqMemoria    string `json:"memoryRequest,omitempty"`
}

type MetricasPod struct {
	Timestamp  time.Time                    `json:"timestamp"`
	Janela     string                       `json:"window,omitempty"`
	Containers map[string]map[string]string `json:"containers"` // container -> recurso -> uso
}

type MetricasNo struct {
	Timestamp time.Time         `json:"timestamp"`
	Janela    string            `json:"window,omitempty"`
	Uso       map[string]string `json:"usage"`
}
