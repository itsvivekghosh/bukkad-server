{{- with secret "database/creds/admin" -}}
database:
  host: postgresql
  port: 5432
  name: bhukkad
  user: {{ .Data.username }}
  password: {{ .Data.password }}
  sslmode: disable
  max_open_conns: 50
  max_idle_conns: 10
  conn_max_lifetime: "5m"
{{- end }}