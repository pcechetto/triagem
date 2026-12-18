{{- define "triagem.fullname" -}}
{{- if contains .Chart.Name .Release.Name -}}
{{- .Release.Name | trunc 40 | trimSuffix "-" -}}
{{- else -}}
{{- printf "%s-%s" .Release.Name .Chart.Name | trunc 40 | trimSuffix "-" -}}
{{- end -}}
{{- end -}}

{{- define "triagem.serviceAccount" -}}
{{- .Values.serviceAccount.name | default (include "triagem.fullname" .) -}}
{{- end -}}

{{/* ClusterRoles are global: the namespace tells two installations apart, and
"webhook" avoids the names of deploy/rbac-*.yaml. */}}
{{- define "triagem.clusterName" -}}
{{- printf "%s-%s-webhook" .Release.Namespace (include "triagem.fullname" .) -}}
{{- end -}}

{{- define "triagem.selector" -}}
app.kubernetes.io/name: {{ .Chart.Name }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}

{{- define "triagem.labels" -}}
{{ include "triagem.selector" . }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" }}
{{- end -}}
