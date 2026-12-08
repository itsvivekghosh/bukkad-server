{{- with secret "pki/issue/services" common_name="gateway.bhukkad.internal" ttl="24h" -}}
pki:
  certificate: {{ .Data.certificate }}
  private_key: {{ .Data.private_key }}
  ca_chain: {{ .Data.ca_chain | join "\n" }}
  expiration: {{ .Data.expiration }}
{{- end }}