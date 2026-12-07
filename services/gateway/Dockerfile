# Kong Gateway Dockerfile
FROM kong:3.4

# Copy Kong declarative configuration
COPY kong.yml /usr/local/kong/declarative/kong.yml

# Set environment variables
ENV KONG_DATABASE=off
ENV KONG_DECLARATIVE_CONFIG=/usr/local/kong/declarative/kong.yml
ENV KONG_PROXY_ACCESS_LOG=/dev/stdout
ENV KONG_PROXY_ERROR_LOG=/dev/stderr
ENV KONG_ADMIN_ACCESS_LOG=/dev/stdout
ENV KONG_ADMIN_ERROR_LOG=/dev/stderr
ENV KONG_ADMIN_LISTEN=0.0.0.0:8001
ENV KONG_PROXY_LISTEN=0.0.0.0:8000, 0.0.0.0:8443 ssl
ENV KONG_PLUGINS=bundled,correlation-id,rate-limiting,jwt,prometheus
ENV KONG_LUA_PACKAGE_PATH=/usr/local/share/lua/5.1/?.lua;;

# Expose ports
EXPOSE 8000 8443 8001

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=10s --retries=3 \
  CMD kong health || exit 1

# Run Kong
CMD ["kong", "start"]
