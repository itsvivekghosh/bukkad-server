{{- with secret "secret/data/auth/config" -}}
vault:
  jwt_secret: {{ .Data.data.jwt_secret }}
  jwt_expiry: {{ .Data.data.jwt_expiry }}
  refresh_expiry: {{ .Data.data.refresh_expiry }}
  bcrypt_cost: {{ .Data.data.bcrypt_cost }}
{{- end }}

{{- with secret "secret/data/auth/totp" -}}
totp:
  issuer: {{ .Data.data.issuer }}
  digits: {{ .Data.data.digits }}
  period: {{ .Data.data.period }}
{{- end }}