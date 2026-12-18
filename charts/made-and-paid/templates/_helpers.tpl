{{/*
Expand the name of the chart.
*/}}
{{- define "made-and-paid.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Create a default fully qualified app name.
We truncate at 63 chars because some Kubernetes name fields are limited to this (by the DNS naming spec).
If release name contains chart name it will be used as a full name.
*/}}
{{- define "made-and-paid.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "made-and-paid.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "made-and-paid.labels" -}}
helm.sh/chart: {{ include "made-and-paid.chart" . }}
{{ include "made-and-paid.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "made-and-paid.selectorLabels" -}}
app.kubernetes.io/name: {{ include "made-and-paid.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Create the name of the service account to use
*/}}
{{- define "made-and-paid.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "made-and-paid.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}

{{- define "made-and-paid.image" -}}
{{- printf "%s:%s" .Values.image.repository (default .Chart.AppVersion .Values.image.tag) }}
{{- end }}

{{/*
Gotenberg's name and selector labels
*/}}
{{- define "made-and-paid.gotenbergName" -}}
{{- printf "%s-gotenberg" (include "made-and-paid.fullname" .) | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "made-and-paid.gotenbergSelectorLabels" -}}
{{ include "made-and-paid.selectorLabels" . }}
app.kubernetes.io/component: pdf
{{- end }}

{{/*
Every pod of the app's image (server, worker, scheduler, migrations) is component "app", so network
policies treat them alike; the process label tells them apart
*/}}
{{- define "made-and-paid.appSelectorLabels" -}}
{{ include "made-and-paid.selectorLabels" . }}
app.kubernetes.io/component: app
{{- end }}

{{- define "made-and-paid.processSelectorLabels" -}}
{{ include "made-and-paid.appSelectorLabels" .root }}
made-and-paid/process: {{ .process }}
{{- end }}

{{- define "made-and-paid.processName" -}}
{{- printf "%s-%s" (include "made-and-paid.fullname" .root) .process | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
RustFS's name and selector labels
*/}}
{{- define "made-and-paid.rustfsName" -}}
{{- printf "%s-rustfs" (include "made-and-paid.fullname" .) | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "made-and-paid.rustfsSelectorLabels" -}}
{{ include "made-and-paid.selectorLabels" . }}
app.kubernetes.io/component: storage
{{- end }}

{{/*
The S3 endpoint the app uses: explicit, or the bundled RustFS
*/}}
{{- define "made-and-paid.s3Endpoint" -}}
{{- if .Values.storage.s3.endpoint }}
{{- .Values.storage.s3.endpoint }}
{{- else if .Values.rustfs.enabled }}
{{- printf "http://%s:9000" (include "made-and-paid.rustfsName" .) }}
{{- else }}
{{- fail "storage.s3.endpoint is required when rustfs.enabled is false" }}
{{- end }}
{{- end }}

{{- define "made-and-paid.configName" -}}
{{- printf "%s-config" (include "made-and-paid.fullname" .) | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Whether files live on a volume
*/}}
{{- define "made-and-paid.localFiles" -}}
{{- if eq .Values.storage.driver "local" -}}
{{- if not .Values.persistence.enabled -}}
{{- fail "storage.driver=local requires persistence.enabled=true for shared files" -}}
{{- end -}}
true
{{- end -}}
{{- end }}

{{/*
The PVC holding uploaded files
*/}}
{{- define "made-and-paid.filesClaim" -}}
{{- default (printf "%s-files" (include "made-and-paid.fullname" .)) .Values.persistence.existingClaim }}
{{- end }}

{{/*
The app's environment: the ConfigMap, the env secret, then extraEnv
*/}}
{{- define "made-and-paid.appEnv" -}}
envFrom:
  - configMapRef:
      name: {{ include "made-and-paid.configName" . }}
  - secretRef:
      name: {{ .Values.envSecretName }}
{{- with .Values.extraEnv }}
env:
  {{- toYaml . | nindent 2 }}
{{- end }}
{{- end }}

{{/*
Writable paths under a read-only root: uploaded files (storage/app) and scratch space
*/}}
{{- define "made-and-paid.appVolumeMounts" -}}
- name: files
  mountPath: /app/storage/app
- name: tmp
  mountPath: /tmp
{{- end }}

{{- define "made-and-paid.appVolumes" -}}
- name: files
  {{- if include "made-and-paid.localFiles" . }}
  persistentVolumeClaim:
    claimName: {{ include "made-and-paid.filesClaim" . }}
  {{- else }}
  emptyDir: {}
  {{- end }}
- name: tmp
  emptyDir: {}
{{- end }}

{{/*
Pod-level settings every process of the app shares
*/}}
{{- define "made-and-paid.appPodSettings" -}}
{{- $process := .process }}
{{- with .root }}
{{- with .Values.imagePullSecrets }}
imagePullSecrets:
  {{- toYaml . | nindent 2 }}
{{- end }}
serviceAccountName: {{ include "made-and-paid.serviceAccountName" . }}
automountServiceAccountToken: {{ .Values.serviceAccount.automount }}
securityContext:
  {{- toYaml .Values.podSecurityContext | nindent 2 }}
{{- with .Values.nodeSelector }}
nodeSelector:
  {{- toYaml . | nindent 2 }}
{{- end }}
{{- $affinity := deepCopy (default dict .Values.affinity) }}
{{- $writers := list "web" "worker" "scheduler" }}
{{- if and (has $process $writers) (include "made-and-paid.localFiles" .) (has "ReadWriteOnce" .Values.persistence.accessModes) }}
  {{- $labels := include "made-and-paid.appSelectorLabels" . | fromYaml }}
  {{- $role := dict "key" "made-and-paid/process" "operator" "In" "values" $writers }}
  {{- $selector := dict "matchLabels" $labels "matchExpressions" (list $role) }}
  {{- $term := dict "labelSelector" $selector "topologyKey" "kubernetes.io/hostname" }}
  {{- $pod := default dict $affinity.podAffinity }}
  {{- $required := default list $pod.requiredDuringSchedulingIgnoredDuringExecution }}
  {{- $_ := set $pod "requiredDuringSchedulingIgnoredDuringExecution" (append $required $term) }}
  {{- $_ := set $affinity "podAffinity" $pod }}
{{- end }}
{{- with $affinity }}
affinity:
  {{- toYaml . | nindent 2 }}
{{- end }}
{{- with .Values.tolerations }}
tolerations:
  {{- toYaml . | nindent 2 }}
{{- end }}
{{- end }}
{{- end }}

{{/*
Pod labels and annotations of one process
*/}}
{{- define "made-and-paid.processPodMetadata" -}}
annotations:
  checksum/config: {{ include (print .root.Template.BasePath "/configmap.yaml") .root | sha256sum }}
  {{- with .root.Values.podAnnotations }}
  {{- toYaml . | nindent 2 }}
  {{- end }}
labels:
  {{- include "made-and-paid.labels" .root | nindent 2 }}
  app.kubernetes.io/component: app
  made-and-paid/process: {{ .process }}
  {{- with .root.Values.podLabels }}
  {{- toYaml . | nindent 2 }}
  {{- end }}
{{- end }}
