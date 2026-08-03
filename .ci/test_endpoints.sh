#!/bin/bash
echo "=== POST /api/v1/enrich (IP: 8.8.8.8) ==="
curl -s -X POST http://localhost:8080/api/v1/enrich \
  -H "Content-Type: application/json" \
  -d '{"ioc_value":"8.8.8.8"}' | python3 -m json.tool

echo ""
echo "=== POST /api/v1/enrich (Domain: suspicious-site.com) ==="
curl -s -X POST http://localhost:8080/api/v1/enrich \
  -H "Content-Type: application/json" \
  -d '{"ioc_value":"suspicious-site.com"}' | python3 -m json.tool

echo ""
echo "=== POST /api/v1/enrich (URL) ==="
curl -s -X POST http://localhost:8080/api/v1/enrich \
  -H "Content-Type: application/json" \
  -d '{"ioc_value":"https://malware.example.com/payload"}' | python3 -m json.tool

echo ""
echo "=== POST /api/v1/enrich (Hash MD5) ==="
curl -s -X POST http://localhost:8080/api/v1/enrich \
  -H "Content-Type: application/json" \
  -d '{"ioc_value":"d41d8cd98f00b204e9800998ecf8427e"}' | python3 -m json.tool

echo ""
echo "=== POST /api/v1/enrich (Email) ==="
curl -s -X POST http://localhost:8080/api/v1/enrich \
  -H "Content-Type: application/json" \
  -d '{"ioc_value":"test@example.com"}' | python3 -m json.tool

echo ""
echo "=== GET /api/v1/providers ==="
curl -s http://localhost:8080/api/v1/providers | python3 -m json.tool

echo ""
echo "=== GET /healthz ==="
curl -s http://localhost:8080/healthz | python3 -m json.tool

echo ""
echo "=== GET /readyz ==="
curl -s http://localhost:8080/readyz | python3 -m json.tool

echo ""
echo "=== GET /version ==="
curl -s http://localhost:8080/version | python3 -m json.tool
