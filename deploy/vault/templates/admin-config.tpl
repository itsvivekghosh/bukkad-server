{{- with secret "secret/data/admin/config" -}}
admin:
  audit_retention_days: {{ .Data.data.audit_retention_days }}
  rate_limit_requests: {{ .Data.data.rate_limit_requests }}
  rate_limit_window: {{ .Data.data.rate_limit_window }}
{{- end }}