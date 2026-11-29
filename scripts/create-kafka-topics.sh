#!/bin/bash
# Create Kafka topics for all services

set -e

KAFKA_BROKER="localhost:9092"

# Wait for Kafka to be ready
echo "Waiting for Kafka to be ready..."
until kafka-topics.sh --list --bootstrap-server localhost:9092 > /dev/null 2>&1; do
    echo "Waiting for Kafka to be ready..."
    sleep 2
done

echo "Kafka is ready. Creating topics..."

# Define topics for each service
declare -A TOPICS

TOPICS["identity"]="identity.user.created identity.user.updated identity.user.deleted identity.token.issued identity.token.revoked identity.device.registered"
TOPICS["catalog"]="catalog.restaurant.created catalog.restaurant.updated catalog.menu.created catalog.menu.updated catalog.menu_item.created catalog.menu_item.updated catalog.category.created"
TOPICS["commerce"]="commerce.order.created commerce.order.updated commerce.order.cancelled commerce.payment.initiated commerce.payment.completed commerce.payment.failed commerce.wallet.credited commerce.wallet.debited commerce.delivery.created commerce.delivery.assigned commerce.delivery.picked_up commerce.delivery.delivered"
TOPICS["engagement"]="engagement.social.post.created engagement.social.post.liked engagement.social.post.commented engagement.notification.sent engagement.notification.read engagement.chat.message.sent engagement.chat.session.started engagement.chat.session.ended"
TOPICS["engagement"]+=" engagement.loyalty.points.earned engagement.loyalty.points.redeemed engagement.referral.created engagement.referral.rewarded"
TOPICS["admin"]="admin.audit.log.created admin.fraud.detected admin.experiment.started admin.experiment.completed admin.support.ticket.created admin.support.ticket.updated admin.support.ticket.resolved"
TOPICS["gateway"]="gateway.routes.updated gateway.config.changed gateway.rate_limit.exceeded gateway.circuit_breaker.opened"
TOPICS["platform-lib"]="platform.cache.invalidated platform.config.updated platform.feature_flag.updated"

echo "Creating Kafka topics..."

for service in "${!TOPICS[@]}"; do
    echo "Creating topics for $service..."
    for topic in ${TOPICS[$service]}; do
        kafka-topics.sh --create \
            --bootstrap-server localhost:9092 \
            --topic "$topic" \
            --partitions 6 \
            --replication-factor 1 \
            --if-not-exists \
            --config cleanup.policy=compact \
            --config retention.ms=604800000 \
            --config segment.bytes=1073741824
        echo "  Created topic: $topic"
    done
done

# Create Dead Letter Queue topics
echo "Creating DLQ topics..."
for service in identity catalog commerce engagement admin gateway; do
    kafka-topics.sh --create \
        --bootstrap-server localhost:9092 \
        --topic "${service}.dlq" \
        --partitions 3 \
        --replication-factor 1 \
        --if-not-exists \
        --config cleanup.policy=compact \
        --config retention.ms=604800000
    echo "  Created DLQ: ${service}.dlq"
done

# Create retry topics
for service in identity catalog commerce engagement admin; do
    kafka-topics.sh --create \
        --bootstrap-server localhost:9092 \
        --topic "${service}.retry" \
        --partitions 3 \
        --replication-factor 1 \
        --if-not-exists
    echo "  Created retry topic: ${service}.retry"
done

echo "All Kafka topics created successfully!"

# List all topics
echo ""
echo "=== Created Topics ==="
kafka-topics.sh --list --bootstrap-server localhost:9092 | sort