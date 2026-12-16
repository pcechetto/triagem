// Package evidence define o pacote de evidências gerado por uma coleta.
// É a fonte única de dados para evidence.json e summary.md. Contém apenas
// fatos observados; nenhuma interpretação ou diagnóstico.
package evidence

import (
	"time"
)

// SchemaVersion muda quando o formato de evidence.json quebra compatibilidade.
// 3: chaves e nomes de arquivo em inglês; code em fatos, notas e lacunas.
const SchemaVersion = 3

// Package é o resultado de uma coleta. Todos os horários estão em UTC.
type Package struct {
	SchemaVersion  int         `json:"schemaVersion"`
	Language       string      `json:"language"` // idioma dos campos de texto, ex.: en, pt-BR
	Kind           string      `json:"kind"`     // "pod", "deploy" ou "node"
	Target         string      `json:"target"`
	CollectedAt    time.Time   `json:"collectedAt"`
	Context        string      `json:"context,omitempty"`
	ClusterVersion string      `json:"clusterVersion,omitempty"`
	CLIVersion     string      `json:"cliVersion,omitempty"`
	Resolution     *Resolution `json:"resolution,omitempty"`
	Parameters     *Parameters `json:"parameters,omitempty"`
	Notes          []Item      `json:"notes,omitempty"`
	KeyFacts       []Fact      `json:"keyFacts"`
	Pod            *Pod        `json:"pod,omitempty"`
	Deployment     *Deployment `json:"deployment,omitempty"`
	Node           *Node       `json:"node,omitempty"`
	Events         []Event     `json:"events"`
	Logs           []Log       `json:"logs,omitempty"`
	Gaps           []Item      `json:"gaps"`
	RawFiles       []string    `json:"rawFiles"`
	SubpackageDirs []string    `json:"subpackages,omitempty"`

	// Arquivos brutos a gravar em raw/, na ordem em que foram coletados.
	Files []File `json:"-"`
	// Pacotes filhos (ex.: um por pod de um deployment), gravados em Dir.
	Subpackages []Subpackage `json:"-"`
}

// Fact é uma seleção do que já está no pacote (término anormal, condição ruim,
// evento Warning agregado), posta no topo para o leitor. Não é diagnóstico.
// Code é estável (ver codes.go): automação e regras usam Code e os campos
// estruturados; Text é para leitura e pode mudar de redação ou idioma.
type Fact struct {
	Code      string     `json:"code"`
	Category  string     `json:"category"`            // container, pod, deployment, node, event, log
	Object    string     `json:"object,omitempty"`    // Kind/nome, ex.: Pod/api-1, Node/n1
	Container string     `json:"container,omitempty"` // fatos de container e de log
	Condition string     `json:"condition,omitempty"` // tipo da condição, ex.: Ready
	Reason    string     `json:"reason,omitempty"`    // reason do Kubernetes, ex.: OOMKilled
	Text      string     `json:"text"`
	At        *time.Time `json:"at,omitempty"`
}

// Item é uma nota ou lacuna: código estável mais texto para leitura.
type Item struct {
	Code string `json:"code"`
	Text string `json:"text"`
}

// Parameters registra os limites da coleta, para o leitor saber o que pode faltar.
type Parameters struct {
	TailLines    int64  `json:"tailLines"`
	LogByteLimit int64  `json:"logByteLimit"`
	ExcerptLines int    `json:"excerptLines"`
	MaxPods      int    `json:"maxPods,omitempty"`
	Access       string `json:"access"`
}

type Subpackage struct {
	Dir     string // relativo ao pacote pai, ex.: pods/<pod>
	Package *Package
}

// Resolution registra como a entrada (ex.: texto da trigger) virou o alvo coletado.
type Resolution struct {
	Input    string   `json:"input"`
	Resolved string   `json:"resolved"`
	Steps    []string `json:"steps"`
}

// AddSubpackage anexa um pacote filho a ser gravado em dir.
func (p *Package) AddSubpackage(dir string, sp *Package) {
	p.Subpackages = append(p.Subpackages, Subpackage{Dir: dir, Package: sp})
	p.SubpackageDirs = append(p.SubpackageDirs, dir)
}

type Deployment struct {
	Namespace    string              `json:"namespace"`
	Name         string              `json:"name"`
	UID          string              `json:"uid"`
	Revision     string              `json:"revision,omitempty"`
	Strategy     string              `json:"strategy,omitempty"`
	CreatedAt    time.Time           `json:"createdAt"`
	Desired      int32               `json:"desired"`
	Ready        int32               `json:"ready"`
	Updated      int32               `json:"updated"`
	Available    int32               `json:"available"`
	Unavailable  int32               `json:"unavailable"`
	Conditions   []Condition         `json:"conditions"`
	ReplicaSets  []ReplicaSetSummary `json:"replicaSets"` // revisão mais recente primeiro
	PodsTotal    int                 `json:"podsTotal"`
	PodSelection string              `json:"podSelection"`
	SelectedPods []PodSummary        `json:"selectedPods"`
}

type ReplicaSetSummary struct {
	Name      string    `json:"name"`
	Revision  string    `json:"revision,omitempty"`
	Current   bool      `json:"current"`
	Images    []string  `json:"images"`
	Desired   int32     `json:"desired"`
	Ready     int32     `json:"ready"`
	CreatedAt time.Time `json:"createdAt"`
}

// File é um artefato bruto; Name é relativo ao diretório raw/.
type File struct {
	Name    string
	Content []byte
}

// NewPackage cria um pacote vazio com horário de coleta normalizado para UTC.
func NewPackage(tipo, alvo string, coletadoEm time.Time) *Package {
	return &Package{
		SchemaVersion: SchemaVersion,
		Kind:          tipo,
		Target:        alvo,
		CollectedAt:   coletadoEm.UTC().Truncate(time.Second),
		Events:        []Event{},
		Gaps:          []Item{},
	}
}

// Gap registra algo que não pôde ser coletado. Gap não é erro fatal.
// code é uma das constantes Gap* de codes.go; text já vem no idioma do pacote.
func (p *Package) Gap(code, text string) {
	p.Gaps = append(p.Gaps, Item{Code: code, Text: text})
}

// HasGap informa se já há uma lacuna com o código.
func (p *Package) HasGap(code string) bool {
	for _, l := range p.Gaps {
		if l.Code == code {
			return true
		}
	}
	return false
}

// AddFile guarda um artefato bruto e registra seu caminho no JSON.
func (p *Package) AddFile(nome string, conteudo []byte) {
	p.Files = append(p.Files, File{Name: nome, Content: conteudo})
	p.RawFiles = append(p.RawFiles, RawDir+"/"+nome)
}

type Pod struct {
	Namespace  string      `json:"namespace"`
	Name       string      `json:"name"`
	UID        string      `json:"uid"`
	Phase      string      `json:"phase"`
	Reason     string      `json:"reason,omitempty"`
	Message    string      `json:"message,omitempty"`
	Ready      string      `json:"ready"` // containers regulares prontos, ex.: "1/2"
	NodeName   string      `json:"nodeName,omitempty"`
	QoS        string      `json:"qos,omitempty"`
	CreatedAt  time.Time   `json:"createdAt"`
	Owners     []Owner     `json:"owners,omitempty"` // do mais próximo ao mais distante
	Conditions []Condition `json:"conditions"`
	Containers []Container `json:"containers"`
	Metrics    *PodMetrics `json:"metrics,omitempty"`
}

type Owner struct {
	Kind      string     `json:"kind"`
	Name      string     `json:"name"`
	Detail    string     `json:"detail,omitempty"`
	Revision  string     `json:"revision,omitempty"`
	Images    []string   `json:"images,omitempty"`
	CreatedAt *time.Time `json:"createdAt,omitempty"`
}

type Condition struct {
	Type           string     `json:"type"`
	Status         string     `json:"status"`
	Reason         string     `json:"reason,omitempty"`
	Message        string     `json:"message,omitempty"`
	LastTransition *time.Time `json:"lastTransition,omitempty"`
}

type Container struct {
	Name            string            `json:"name"`
	Init            bool              `json:"init,omitempty"`
	Image           string            `json:"image"`
	ImageID         string            `json:"imageId,omitempty"` // digest efetivamente em execução
	Ready           bool              `json:"ready"`
	RestartCount    int32             `json:"restartCount"`
	State           State             `json:"state"`
	LastTermination *Termination      `json:"lastTermination,omitempty"` // lastState.terminated
	Requests        map[string]string `json:"requests,omitempty"`
	Limits          map[string]string `json:"limits,omitempty"`
	Probes          []Probe           `json:"probes,omitempty"`
	Env             []EnvRef          `json:"env,omitempty"`     // nomes e fontes; valores nunca
	LogNote         string            `json:"logNote,omitempty"` // ex.: nunca iniciou, log vazio
}

type Probe struct {
	Type             string `json:"type"`   // liveness, readiness, startup
	Action           string `json:"action"` // ex.: httpGet :80/healthz, exec cat /tmp/pronto
	InitialDelay     int32  `json:"initialDelaySeconds"`
	Period           int32  `json:"periodSeconds"`
	Timeout          int32  `json:"timeoutSeconds"`
	SuccessThreshold int32  `json:"successThreshold"`
	FailureThreshold int32  `json:"failureThreshold"`
}

type EnvRef struct {
	Name   string `json:"name"`
	Source string `json:"source"` // literal, redacted; literal, empty; secret <nome>/<chave>, configMap ..., fieldRef ...
}

// State espelha containerStatus.state. Type: running, waiting, terminated ou unknown.
type State struct {
	Type        string       `json:"type"`
	Reason      string       `json:"reason,omitempty"`
	Message     string       `json:"message,omitempty"`
	StartedAt   *time.Time   `json:"startedAt,omitempty"`
	Termination *Termination `json:"termination,omitempty"`
}

type Termination struct {
	Reason     string     `json:"reason,omitempty"`
	Message    string     `json:"message,omitempty"`
	ExitCode   int32      `json:"exitCode"`
	Signal     int32      `json:"signal,omitempty"`
	StartedAt  *time.Time `json:"startedAt,omitempty"`
	FinishedAt *time.Time `json:"finishedAt,omitempty"`
}

type Event struct {
	Object    string     `json:"object"` // ex.: Pod/nome, ReplicaSet/nome, Node/nome
	Type      string     `json:"type"`   // Normal ou Warning
	Reason    string     `json:"reason"`
	Message   string     `json:"message"`
	Source    string     `json:"source,omitempty"`
	Count     int32      `json:"count"`
	FirstSeen *time.Time `json:"firstSeen,omitempty"`
	LastSeen  *time.Time `json:"lastSeen,omitempty"`
}

// At devolve o horário mais recente conhecido do evento.
func (e Event) At() time.Time {
	if e.LastSeen != nil {
		return *e.LastSeen
	}
	if e.FirstSeen != nil {
		return *e.FirstSeen
	}
	return time.Time{}
}

type Log struct {
	Container  string   `json:"container"`
	Previous   bool     `json:"previous"`
	File       string   `json:"file"`
	Bytes      int      `json:"bytes"`
	Lines      int      `json:"lines"`
	Excerpt    []string `json:"excerpt"`              // últimas linhas, repetidas condensadas
	ErrorLines []string `json:"errorLines,omitempty"` // linhas de erro fora do trecho, "L<n>: texto"
	// SameAsPrevious: o trecho atual repete o da execução anterior (ignorando
	// horários) e foi omitido; comum em reinício em loop.
	SameAsPrevious bool `json:"sameAsPrevious,omitempty"`
}

type Node struct {
	Name          string            `json:"name"`
	Unschedulable bool              `json:"unschedulable,omitempty"`
	Conditions    []Condition       `json:"conditions"`
	Capacity      map[string]string `json:"capacity,omitempty"`
	Allocatable   map[string]string `json:"allocatable,omitempty"`
	Taints        []string          `json:"taints,omitempty"`
	Info          *NodeInfo         `json:"info,omitempty"`
	Allocation    []Allocation      `json:"allocation,omitempty"`
	Pods          []PodSummary      `json:"pods,omitempty"` // ordenados por restarts, decrescente
	PodSelection  string            `json:"podSelection,omitempty"`
	PodsOmitted   int               `json:"podsOmitted,omitempty"`
	Metrics       *NodeMetrics      `json:"metrics,omitempty"`
}

type NodeInfo struct {
	Kernel       string `json:"kernel,omitempty"`
	OS           string `json:"os,omitempty"`
	Kubelet      string `json:"kubelet,omitempty"`
	Runtime      string `json:"runtime,omitempty"`
	Architecture string `json:"architecture,omitempty"`
}

// Allocation compara a soma de requests e limits dos pods não terminados com o allocatable.
type Allocation struct {
	Resource    string  `json:"resource"`
	Allocatable string  `json:"allocatable"`
	Requests    string  `json:"requests"`
	PctRequests float64 `json:"pctRequests"`
	Limits      string  `json:"limits,omitempty"`
	PctLimits   float64 `json:"pctLimits,omitempty"`
}

type PodSummary struct {
	Namespace     string `json:"namespace"`
	Name          string `json:"name"`
	Phase         string `json:"phase"`
	Ready         string `json:"ready"`
	Restarts      int32  `json:"restarts"`
	LastReason    string `json:"lastReason,omitempty"`
	MemoryRequest string `json:"memoryRequest,omitempty"`
}

type PodMetrics struct {
	Timestamp  time.Time                    `json:"timestamp"`
	Window     string                       `json:"window,omitempty"`
	Containers map[string]map[string]string `json:"containers"` // container -> recurso -> uso
}

type NodeMetrics struct {
	Timestamp time.Time         `json:"timestamp"`
	Window    string            `json:"window,omitempty"`
	Usage     map[string]string `json:"usage"`
}
