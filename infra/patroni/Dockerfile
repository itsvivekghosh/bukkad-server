# Minimal Patroni + PostgreSQL 16 image (Alpine) for the HA topology.
# Build: docker build -f infra/patroni/Dockerfile -t bhukkad-patroni:16 infra/patroni
FROM postgres:16-alpine

RUN apk add --no-cache python3 py3-pip \
 && pip3 install --no-cache-dir --break-system-packages "patroni[etcd,psycopg2-binary]==4.0.3" \
 && mkdir -p /etc/patroni /var/lib/postgresql/data /var/run/postgresql \
 && chown -R postgres:postgres /var/lib/postgresql /var/run/postgresql /etc/patroni

COPY patroni.yml.tmpl /etc/patroni/patroni.yml.tmpl
COPY entrypoint.sh /usr/local/bin/entrypoint.sh
RUN chmod +x /usr/local/bin/entrypoint.sh

USER postgres
ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
