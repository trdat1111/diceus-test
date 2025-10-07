#!/bin/bash

echo "Message Service Test"
echo

echo "Health Check:"
HEALTH=$(curl -s http://localhost:8081/health 2>/dev/null)
if [ "$HEALTH" = "OK" ]; then
    echo "  Application running"
else
    echo "  Application not running"
    exit 1
fi

echo
echo "Service Status:"
STATUS=$(curl -s http://localhost:8081/api/messages/status 2>/dev/null | jq -r '.is_running' 2>/dev/null)
echo "  Running: $STATUS"

if [ "$STATUS" = "false" ]; then
    echo "  Starting service..."
    curl -s -X POST http://localhost:8081/api/messages/start > /dev/null
fi

echo
echo "Messages Sent:"
SENT_COUNT=$(curl -s http://localhost:8081/api/messages/sent 2>/dev/null | jq '. | length' 2>/dev/null)
echo "  Count: $SENT_COUNT"

echo
echo "Endpoints:"
echo "  API: http://localhost:8081"
echo "  Swagger: http://localhost:8081/swagger/index.html"
echo "  Webhook: https://webhook.site/1e53e579-aa16-4ffc-99d6-f5f37410ad56"

echo
echo "Test complete"