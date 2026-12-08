{{- with secret "secret/data/engagement/config" -}}
engagement:
  events_topic: {{ .Data.data.events_topic }}
  batch_size: {{ .Data.data.batch_size }}
  flush_interval: {{ .Data.data.flush_interval }}
{{- end }}