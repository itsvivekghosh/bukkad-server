{{- with secret "secret/data/commerce/config" -}}
commerce:
  payment_gateway: {{ .Data.data.payment_gateway }}
  webhook_secret: {{ .Data.data.webhook_secret }}
{{- end }}