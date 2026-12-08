{{- with secret "secret/data/gateway/config" -}}
gateway:
  rate_limit_requests: {{ .Data.data.rate_limit_requests }}
  rate_limit_window: {{ .Data.data.rate_limit_window }}
  cors_origins: {{ .Data.data.cors_origins }}
  tls_cert_path: {{ .Data.data.tls_cert_path }}
  tls_key_path: {{ .Data.data.tls_key_path }}
{{- end }}