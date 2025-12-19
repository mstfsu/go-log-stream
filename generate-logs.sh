#!/bin/bash

LOG_FILE="application.log"

levels=("INFO" "WARN" "ERROR")
messages_info=(
    "Processing user request"
    "Cache hit for key"
    "Database query executed successfully"
    "API request completed"
    "Background job started"
    "Configuration reloaded"
    "Health check passed"
    "Metrics collected"
    "Session created"
    "Data synchronized"
)

messages_warn=(
    "High memory usage detected"
    "Slow query detected"
    "Connection pool at 80% capacity"
    "Rate limit approaching"
    "Cache miss for frequently accessed key"
    "Deprecated API endpoint used"
    "Retry attempt"
)

messages_error=(
    "Database connection failed"
    "Authentication failed"
    "Payment processing error"
    "External API timeout"
    "File not found"
    "Invalid request format"
    "Service unavailable"
)

echo "Starting continuous log generation..."
echo "Press Ctrl+C to stop"
echo ""

while true; do
    timestamp=$(date "+%Y-%m-%d %H:%M:%S")

    rand=$((RANDOM % 100))

    if [ $rand -lt 60 ]; then
        level="INFO"
        msg_idx=$((RANDOM % ${#messages_info[@]}))
        message="${messages_info[$msg_idx]}"
    elif [ $rand -lt 85 ]; then
        level="WARN"
        msg_idx=$((RANDOM % ${#messages_warn[@]}))
        message="${messages_warn[$msg_idx]}"
    else
        level="ERROR"
        msg_idx=$((RANDOM % ${#messages_error[@]}))
        message="${messages_error[$msg_idx]}"
    fi

    echo "$timestamp $level $message" >> "$LOG_FILE"
    echo "$timestamp $level $message"

    sleep_time=$(awk -v min=0.5 -v max=2 'BEGIN{srand(); print min+rand()*(max-min)}')
    sleep $sleep_time
done
