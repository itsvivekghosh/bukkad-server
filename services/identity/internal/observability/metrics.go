package observability

// Metrics returns Prometheus metrics in text format.
func Metrics() string {
	// This is a placeholder - in production, use promhttp.Handler()
	// For now, return basic metrics
	return `# HELP service_up Service is up
# TYPE service_up gauge
service_up{service="identity"} 1
# HELP build_info Build information
# TYPE build_info gauge
build_info{service="identity",version="1.0.0"} 1
`
}