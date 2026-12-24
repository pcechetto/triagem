{{- define "triagem.fullname" -}}
{{- if contains .Chart.Name .Release.Name -}}
{{- .Release.Name | trunc 40 | trimSuffix "-" -}}
{{- else -}}
{{- printf "%s-%s" .Release.Name .Chart.Name | trunc 40 | trimSuffix "-" -}}
{{- end -}}
{{- end -}}

{{- define "triagem.serviceAccount" -}}
{{- include "triagem.text" (list "serviceAccount.name" .Values.serviceAccount.name) | default (include "triagem.fullname" .) -}}
{{- end -}}

{{/* A name or a tag of the user: (list "<value>" .Values.<value>). A number is refused, because the
file of values has already changed it: 0123 loses the zero, 1.10 becomes 1.1 and 12345678 becomes 1.2345678e+07. */}}
{{- define "triagem.text" -}}
{{- $value := index . 1 -}}
{{- if kindIs "string" $value -}}
{{- $value -}}
{{- else if not (kindIs "invalid" $value) -}}
{{- fail (printf "%s must be a text: write the number in quotes in the values file, or use --set-string" (index . 0)) -}}
{{- end -}}
{{- end -}}

{{/* ClusterRoles are global: the namespace tells two installations apart, with a ":", which
no namespace or release has. "webhook" avoids the names of deploy/rbac-*.yaml. */}}
{{- define "triagem.clusterName" -}}
{{- printf "%s:%s-webhook" .Release.Namespace (include "triagem.fullname" .) -}}
{{- end -}}

{{- define "triagem.selector" -}}
app.kubernetes.io/name: {{ .Chart.Name }}
app.kubernetes.io/instance: {{ .Release.Name | quote }}
{{- end -}}

{{- define "triagem.labels" -}}
{{ include "triagem.selector" . }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" }}
{{- end -}}
