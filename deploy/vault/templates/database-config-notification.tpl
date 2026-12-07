{{- with secret "database/creds/notification" -}}
database:
  host: postgresql
  port: 5432
  name: bhukkad
  user: {{ .Data.username }}
  password: {{ .Data.password }}
  sslmode: disable
  max_open_conns: 25
  max_idle_conns: 5
  conn_max_lifetime: "5m"
{{- end }}