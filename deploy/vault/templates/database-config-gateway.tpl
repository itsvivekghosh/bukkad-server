{{- with secret "database/creds/gateway" -}}
database:
  host: postgresql
  port: 5432
  name: bhukkad
  user: {{ .Data.username }}
  password: {{ .Data.password }}
  sslmode: disable
  max_open_conns: 10
  max_idle_conns: 2
  conn_max_lifetime: "5m"
{{- end }}