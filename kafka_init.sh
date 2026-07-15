#!/usr/bin/env bash
set -e

CONTAINER_NAME="kafka"
BOOTSTRAP_SERVER="localhost:9092"
TOPICS=("order-confirmed" "order-delivered" "otp-sent")

echo "Checking if Kafka container '$CONTAINER_NAME' is running..."
if [ "$(docker inspect -f '{{.State.Running}}' $CONTAINER_NAME 2>/dev/null)" != "true" ]; then
    echo "Error: Container '$CONTAINER_NAME' is not running. Please start it first."
    exit 1
fi

echo "Waiting for Kafka to be ready..."
until docker exec $CONTAINER_NAME /opt/kafka/bin/kafka-broker-api-versions.sh --bootstrap-server $BOOTSTRAP_SERVER >/dev/null 2>&1; do
    echo "Kafka is still initializing... retrying in 2 seconds"
    sleep 2
done

echo "Kafka is ready! Creating topics..."

for TOPIC in "${TOPICS[@]}"; do
    echo "Creating topic: $TOPIC"
    docker exec -it $CONTAINER_NAME /opt/kafka/bin/kafka-topics.sh \
      --bootstrap-server $BOOTSTRAP_SERVER \
      --create \
      --topic "$TOPIC" \
      --partitions 1 \
      --replication-factor 1 \
      --if-not-exists
done

echo "Done! All topics verified."
