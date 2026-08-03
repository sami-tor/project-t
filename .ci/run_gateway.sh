#!/bin/bash
export GOROOT=$HOME/go-sdk
export GOPATH=$HOME/go
export PATH=$GOROOT/bin:$GOPATH/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
cd "/mnt/c/Users/Marhaba Tech/Desktop/Projectss/Project-T/services/gateway"
go build -o /tmp/projectt-gateway -ldflags "-X main.serviceSlugValue=gateway" ./...
echo "BUILDEXIT=$?"
# Run the gateway
/tmp/projectt-gateway &
GATEWAY_PID=$!
echo "Gateway PID: $GATEWAY_PID"
# Wait for it to start
sleep 2
# Test the endpoints
echo ""
echo "=== Testing endpoints ==="
echo "--- GET / ---"
curl -s http://localhost:8080/ | head -c 500
echo ""
echo ""
echo "--- GET /healthz ---"
curl -s http://localhost:8080/healthz
echo ""
echo ""
echo "--- GET /readyz ---"
curl -s http://localhost:8080/readyz
echo ""
echo ""
echo "--- GET /version ---"
curl -s http://localhost:8080/version
echo ""
echo ""
echo "--- GET /api/v1/providers ---"
curl -s http://localhost:8080/api/v1/providers
echo ""
echo ""
echo "--- POST /api/v1/enrich (IP) ---"
curl -s -X POST http://localhost:8080/api/v1/enrich -H "Content-Type: application/json" -d '{"ioc_value":"8.8.8.8"}'
echo ""
echo ""
echo "--- POST /api/v1/enrich (Domain) ---"
curl -s -X POST http://localhost:8080/api/v1/enrich -H "Content-Type: application/json" -d '{"ioc_value":"example.com"}'
echo ""
echo ""
echo "--- POST /api/v1/enrich (URL) ---"
curl -s -X POST http://localhost:8080/api/v1/enrich -H "Content-Type: application/json" -d '{"ioc_value":"https://malware.example.com/payload"}'
echo ""
echo ""
echo "--- POST /api/v1/enrich (Hash) ---"
curl -s -X POST http://localhost:8080/api/v1/enrich -H "Content-Type: application/json" -d '{"ioc_value":"d41d8cd98f00b204e9800998ecf8427e"}'
echo ""
echo ""
echo "--- POST /api/v1/enrich (Email) ---"
curl -s -X POST http://localhost:8080/api/v1/enrich -H "Content-Type: application/json" -d '{"ioc_value":"test@example.com"}'
echo ""
echo ""
echo "=== All tests done ==="
# Kill the gateway
kill $GATEWAY_PID 2>/dev/null
echo "Gateway stopped"
