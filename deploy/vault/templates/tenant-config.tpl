{{- with secret "secret/data/tenant/config" -}}
tenant:
  default_quota_gb: {{ .Data.data.default_quota_gb }}
  max_custom_domains: {{ .Data.data.max_custom_domains }}
{{- end }}