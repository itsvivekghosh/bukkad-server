{{- with secret "secret/data/notification/config" -}}
notification:
  email_provider: {{ .Data.data.email_provider }}
  sms_provider: {{ .Data.data.sms_provider }}
  push_provider: {{ .Data.data.push_provider }}
  template_cache_ttl: {{ .Data.data.template_cache_ttl }}
{{- end }}