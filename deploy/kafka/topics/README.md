# Kafka Topic Configuration

This directory contains topic configuration for automated topic creation.

## Topic Definitions

Topics are created by the `kafka-topic-init` service with the following configuration:

| Topic | Partitions | Replication Factor | Min ISR | Retention | Cleanup Policy |
|-------|-----------|-------------------|---------|-----------|----------------|
| orders | 12 | 3 | 2 | 7 days | delete,compact |
| payments | 12 | 3 | 2 | 7 days | delete,compact |
| deliveries | 12 | 3 | 2 | 7 days | delete,compact |
| notifications | 12 | 3 | 2 | 7 days | delete,compact |
| users | 12 | 3 | 2 | 7 days | delete,compact |
| restaurants | 12 | 3 | 2 | 7 days | delete,compact |
| menu-items | 12 | 3 | 2 | 7 days | delete,compact |
| loyalty-events | 12 | 3 | 2 | 7 days | delete,compact |
| fraud-events | 12 | 3 | 2 | 7 days | delete,compact |
| audit-logs | 12 | 3 | 2 | 7 days | delete,compact |
| analytics-events | 12 | 3 | 2 | 7 days | delete,compact |
| chat-messages | 12 | 3 | 2 | 7 days | delete,compact |

## Topic Creation

Topics are created automatically on startup by `kafka-topic-init` service:

```bash
kafka-topics --create --if-not-exists \
  --bootstrap-server kafka-1:9093,kafka-2:9093,kafka-3:9093,kafka-4:9093,kafka-5:9093,kafka-6:9093 \
  --command-config /kafka/jaas/client.properties \
  --replication-factor 3 \
  --partitions 12 \
  --config min.insync.replicas=2 \
  --config cleanup.policy=delete,compact \
  --config retention.ms=604800000 \
  --topic <topic-name>
```

## Manual Topic Management

### Create Topic
```bash
kafka-topics --create \
  --bootstrap-server kafka-1:9093 \
  --command-config /kafka/jaas/client.properties \
  --replication-factor 3 \
  --partitions 12 \
  --config min.insync.replicas=2 \
  --topic new-topic
```

### List Topics
```bash
kafka-topics --list \
  --bootstrap-server kafka-1:9093 \
  --command-config /kafka/jaas/client.properties
```

### Describe Topic
```bash
kafka-topics --describe \
  --bootstrap-server kafka-1:9093 \
  --command-config /kafka/jaas/client.properties \
  --topic orders
```

### Alter Topic Config
```bash
kafka-configs --alter \
  --bootstrap-server kafka-1:9093 \
  --command-config /kafka/jaas/client.properties \
  --entity-type topics \
  --entity-name orders \
  --add-config retention.ms=86400000
```

### Delete Topic
```bash
kafka-topics --delete \
  --bootstrap-server kafka-1:9093 \
  --command-config /kafka/jaas/client.properties \
  --topic old-topic
```

## Rack Awareness

Topics are distributed across AZs using broker rack awareness:

- AZ-1: kafka-1, kafka-4
- AZ-2: kafka-2, kafka-5
- AZ-3: kafka-3, kafka-6

Replicas are placed on different racks (AZs) for HA.