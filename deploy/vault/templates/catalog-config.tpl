{{- with secret "secret/data/catalog/config" -}}
catalog:
  search_index: {{ .Data.data.search_index }}
  cache_ttl: {{ .Data.data.cache_ttl }}
{{- end }}