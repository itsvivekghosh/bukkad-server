{{- with secret "secret/data/shared/postgresql" -}}
postgresql:
  host: {{ .Data.data.host }}
  port: {{ .Data.data.port }}
  database: {{ .Data.data.database }}
  sslmode: {{ .Data.data.sslmode }}
{{- end }}

{{- with secret "secret/data/shared/redis" -}}
redis:
  host: {{ .Data.data.host }}
  port: {{ .Data.data.port }}
  db: {{ .Data.data.db }}
  password: ""
{{- end }}

{{- with secret "secret/data/shared/kafka" -}}
kafka:
  brokers: {{ .Data.data.brokers }}
  topic_prefix: {{ .Data.data.topic_prefix }}
{{- end }}

{{- with secret "secret/data/shared/minio" -}}
minio:
  endpoint: {{ .Data.data.endpoint }}
  access_key: {{ .Data.data.access_key }}
  secret_key: {{ .Data.data.secret_key }}
  bucket: {{ .Data.data.bucket }}
  use_ssl: {{ .Data.data.use_ssl }}
{{- end }}

{{- with secret "secret/data/shared/elasticsearch" -}}
elasticsearch:
  hosts: {{ .Data.data.hosts }}
  username: {{ .Data.data.username }}
  password: {{ .Data.data.password }}
{{- end }}