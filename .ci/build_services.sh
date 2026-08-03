#!/bin/bash
export GOROOT=$HOME/go-sdk
export GOPATH=$HOME/go
export PATH=$GOROOT/bin:$GOPATH/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
cd "/mnt/c/Users/Marhaba Tech/Desktop/Projectss/Project-T"
for d in services/admin services/ai-gateway services/coordinator services/gateway services/scheduler services/search services/worker; do
    echo "Building $d..."
    (cd "$d" && go build ./... 2>&1) || echo "FAILED: $d"
done
echo "DONE"
