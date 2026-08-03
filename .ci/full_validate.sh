#!/bin/bash
export GOROOT=$HOME/go-sdk
export GOPATH=$HOME/go
export PATH=$GOROOT/bin:$GOPATH/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
cd "/mnt/c/Users/Marhaba Tech/Desktop/Projectss/Project-T/internal"
echo "=== Build ==="
go build ./... 2>&1
echo "BUILDEXIT=$?"
echo "=== Test ==="
go test ./... 2>&1
echo "TESTEXIT=$?"
echo "=== Lint ==="
/home/anon/go/bin/golangci-lint run ./... 2>&1
echo "LINTEXIT=$?"
