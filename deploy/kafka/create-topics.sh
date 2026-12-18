#!/bin/bash
# Kafka Topic Creation Script for 10K TPS
# Creates topics with 24 partitions and replication factor 3

set -euo pipefail

# Configuration
KAFKA_BROKERS="${KAFKA_BROKERS:-kafka:9092}"
TOPIC_PREFIX="${TOPIC_PREFIX:-commerce}"
PARTITIONS="${PARTITIONS:-24}"
REPLICATION_FACTOR="${REPLICATION_FACTOR:-3}"

# Topics to create
TOPICS=(
    "${TOPIC_PREFIX}-events"
    "${TOPIC_PREFIX}-orders"
    "${TOPIC_PREFIX}-payments"
    "${TOPIC_PREFIX}-deliveries"
    "${TOPIC_PREFIX}-saga-events"
    "${TOPIC_PREFIX}-outbox-events"
    "${TOPIC_PREFIX}-dead-letter"
)

# Wait for Kafka to be ready
echo "Waiting for Kafka brokers at ${KAFKA_BROKERS}..."
for broker in ${KAFKA_BROKERS//,/ }; do
    echo "Checking broker: ${broker}"
    while ! nc -z $(echo ${broker} | cut -d: -f1) $(echo ${broker} | cut -d: -f2); do
        echo "Waiting for ${broker}..."
        sleep 2
    done
    echo "Broker ${broker} is ready"
done

# Create topics
for topic in "${TOPICS[@]}"; do
    echo "Creating topic: ${topic} with ${PARTITIONS} partitions, replication factor ${REPLICATION_FACTOR}"
    
    kafka-topics.sh \
        --bootstrap-server "${KAFKA_BROKERS}" \
        --create \
        --topic "${topic}" \
        --partitions "${PARTITIONS}" \
        --replication-factor "${REPLICATION_FACTOR}" \
        --config cleanup.policy=delete \
        --config retention.ms=604800000 \
        --config segment.bytes=1073741824 \
        --config segment.ms=3600000 \
        --config compression.type=snappy \
        --config min.insync.replicas=2 \
        --if-not-exists
    
    if [ $? -eq 0 ]; then
        echo "✓ Topic ${topic} created successfully"
    else
        echo "✗ Failed to create topic ${topic}" >&2
        exit 1
    fi
done

# Verify topics
echo ""
echo "Verifying created topics:"
kafka-topics.sh --bootstrap-server "${KAFKA_BROKERS}" --list

# Show partition details
echo ""
echo "Partition details:"
for topic in "${TOPICS[@]}"; do
    echo "--- ${topic} ---"
    kafka-topics.sh --bootstrap-server "${KAFKA_BROKERS}" --describe --topic "${topic}"
done

echo ""
echo "✅ All topics created successfully with ${PARTITIONS} partitions and replication factor ${REPLICATION_FACTOR}"