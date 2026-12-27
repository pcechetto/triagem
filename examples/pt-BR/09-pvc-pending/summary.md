# Evidências: pod triagem-lab/pvc-7d4775484d-7c242

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 23:32:13
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.18.0
- Alvo recebido: `triagem-lab/pvc-7d4775484d-7c242`, resolvido como Pod triagem-lab/pvc-7d4775484d-7c242
  - Pod triagem-lab/pvc-7d4775484d-7c242 existe

## O que foi observado

- Fase: Pending, sem nó
- Containers prontos: 0/1 (`app` unknown)
- Restarts: 0
- Último término: nenhum registrado
- Condições do pod em False: PodScheduled (Unschedulable)
- Eventos Warning: FailedScheduling 7x em Pod/pvc-7d4775484d-7c242, último em 2026-12-26 23:29:18; ProvisioningFailed 26x em PersistentVolumeClaim/pvc-data, último em 2026-12-26 23:29:30
- Log de `app`: nunca iniciou (sem status); sem logs

### Fatos principais

- pod sem nó atribuído (fase Pending)
- PersistentVolumeClaim pvc-data (volume data) na fase Pending
- 2026-12-26 23:23:22: condição PodScheduled=False (Unschedulable)
- 2026-12-26 23:29:30: PersistentVolumeClaim/pvc-data: ProvisioningFailed 26x; última mensagem: storageclass.storage.k8s.io "does-not-exist" not found
- 2026-12-26 23:29:18: Pod/pvc-7d4775484d-7c242: FailedScheduling 7x; última mensagem: 0/4 nodes are available: pod has unbound immediate PersistentVolumeClaims. not found

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### VolumeClaimNotBound: PersistentVolumeClaim/pvc-data

A PersistentVolumeClaim pvc-data pede a StorageClass does-not-exist, que não existe, então nenhum volume é provisionado para ela e o pod fica esperando.

Evidências:

- `evidence.json` `/pod/claims/0/phase`: `Pending`
- `evidence.json` `/pod/claims/0/storageClass`: `does-not-exist`
- `evidence.json` `/events/2/message`: `storageclass.storage.k8s.io "does-not-exist" not found`
- `evidence.json` `/pod/conditions/0/message`: `0/4 nodes are available: pod has unbound immediate PersistentVolumeClaims. not found`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja o status e os eventos da claim: `kubectl -n triagem-lab describe pvc pvc-data`
- liste as classes que o cluster tem (a padrão vem marcada): `kubectl get storageclass`
- o storageClassName não muda numa claim que já existe: crie a claim de novo com uma classe existente, ou crie a classe que falta

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: não agendado
- QoS: Burstable
- Criado em: 2026-12-26 23:23:22
- Owner: Deployment/pvc (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/pvc-7d4775484d (revisão 1, criado em 2026-12-26 23:23:22, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | unknown | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Configuração dos containers

- **app**: imagem `busybox:1.36`
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: nunca iniciou (sem status); sem logs

### PersistentVolumeClaims

| Volume | Claim | Fase | StorageClass | Modos de acesso | Pedido | PersistentVolume |
|---|---|---|---|---|---|---|
| data | pvc-data | Pending | does-not-exist | ReadWriteOnce | 1Gi | - |

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodScheduled | False | Unschedulable | 2026-12-26 23:23:22 | 0/4 nodes are available: pod has unbound immediate PersistentVolumeClaims. not found |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 23:23:22 | Pod/pvc-7d4775484d-7c242 | pod criado |
| 2026-12-26 23:23:22 | ReplicaSet/pvc-7d4775484d | [Normal] SuccessfulCreate: Created pod: pvc-7d4775484d-7c242 |
| 2026-12-26 23:29:18 | Pod/pvc-7d4775484d-7c242 | [Warning] FailedScheduling: 0/4 nodes are available: pod has unbound immediate PersistentVolumeClaims. not found (7x, primeiro em 2026-12-26 23:23:22) |
| 2026-12-26 23:29:30 | PersistentVolumeClaim/pvc-data | [Warning] ProvisioningFailed: storageclass.storage.k8s.io "does-not-exist" not found (26x, primeiro em 2026-12-26 23:23:22) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
