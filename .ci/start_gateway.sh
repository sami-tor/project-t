#!/bin/bash
export GOROOT=$HOME/go-sdk
export GOPATH=$HOME/go
export PATH=$GOROOT/bin:$GOPATH/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
cd "/mnt/c/Users/Marhaba Tech/Desktop/Projectss/Project-T/services/gateway"
go build -o /tmp/projectt-gateway -ldflags "-X main.serviceSlugValue=gateway" ./...
echo "Build complete. Starting gateway on :8080..."
exec /tmp/projectt-gateway
