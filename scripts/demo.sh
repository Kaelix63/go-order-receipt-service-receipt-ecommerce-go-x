#!/bin/sh
set -eu

curl --fail-with-body --request POST http://localhost:8080/order-updates \
  --header 'Content-Type: application/json' \
  --data '{"order_id":"ORDER-1042","customer":"Ava Chen","email":"buyer@example.com","status":"paid","amount_cents":2599,"currency":"USD"}'
