# Redis Cluster Configuration

This directory contains configuration files for a 6-node Redis Cluster (3 masters + 3 replicas) with TLS support.

## Files

- `redis-cluster.conf` - Main cluster configuration (shared by all nodes)
- `redis-node.conf` - Individual node configuration template
- `redis-cluster-init.sh` - Cluster initialization script

## Cluster Topology

```
AZ-1:
  redis-1 (Master)  - Port 6380, Bus 16380, Slots 0-5460
  redis-4 (Replica) - Port 6383, Bus 16383, Replicates redis-2 (cross-AZ)

AZ-2:
  redis-2 (Master)  - Port 6381, Bus 16381, Slots 5461-10922
  redis-5 (Replica) - Port 6384, Bus 16384, Replicates redis-3 (cross-AZ)

AZ-3:
  redis-3 (Master)  - Port 6382, Bus 16382, Slots 10923-16383
  redis-6 (Replica) - Port 6385, Bus 16385, Replicates redis-1 (cross-AZ)
```

## Slot Distribution

- 16384 total slots
- 3 masters = ~5461 slots each
- Master 1: 0-5460
- Master 2: 5461-10922
- Master 3: 10923-16383

## TLS Configuration

- Client TLS: Port 6380-6385
- Cluster Bus TLS: Port 16380-16385
- Certificates mounted from `./deploy/tls/certs/redis/`
- CA certificate mounted from `./deploy/tls/certs/ca.pem`

## Persistence

- AOF enabled with `appendfsync everysec`
- AOF rewrite triggered at 100% growth
- RDB disabled (AOF preferred for cluster)

## Memory

- Max memory: 2GB per node
- Eviction policy: allkeys-lru
- Active defragmentation enabled

## Cluster Initialization

Run the initialization script after all nodes are healthy:

```bash
./redis-cluster-init.sh --create --password <password> --tls
```

Or with Docker Compose:
```bash
docker compose -f docker-compose.yml -f docker-compose.ha.yml up -d redis-cluster-init
```

## Client Configuration

Services connect using cluster-aware clients with these environment variables:

```
REDIS_CLUSTER_NODES=redis-1:6380,redis-2:6381,redis-3:6382,redis-4:6383,redis-5:6384,redis-6:6385
REDIS_PASSWORD=<password>
REDIS_TLS_ENABLED=true
REDIS_TLS_CA_CERT=/app/tls/ca.pem
REDIS_TLS_CERT=/app/tls/client.pem
REDIS_TLS_KEY=/app/tls/client-key.pem
```

## Health Checks

Each node has a health check:
```bash
redis-cli --tls --cert /redis/tls/redis.pem --key /redis/tls/redis-key.pem --cacert /redis/tls/ca.pem ping
```

## Monitoring

Key metrics to monitor:
- Cluster slots coverage (should be 16384)
- Master/replica status
- Memory usage per node
- Connected clients
- Replication lag
- AOF rewrite status

## Failure Scenarios

### Master Failure
- Replica automatically promoted
- Cluster rebalances slots
- Clients redirected via MOVED/ASK responses

### Network Partition
- Minority partition becomes read-only
- Majority partition continues serving writes
- Automatic recovery on partition heal

## Backup

AOF files provide point-in-time recovery:
```bash
# Copy AOF files
cp /data/appendonly-*.aof /backup/

# Restore
redis-server --appendonly yes --appendfilename "appendonly.aof"
```

## Scaling

To add nodes:
1. Start new node with `--cluster-enabled yes`
2. Run `redis-cli --cluster add-node`
3. Reshard slots: `redis-cli --cluster reshard`

To remove nodes:
1. Reshard slots away from node
2. Run `redis-cli --cluster del-node`
3. Stop node