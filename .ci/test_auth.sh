#!/bin/bash
export GOROOT=$HOME/go-sdk
export GOPATH=$HOME/go
export PATH=$GOROOT/bin:$GOPATH/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
cd "/mnt/c/Users/Marhaba Tech/Desktop/Projectss/Project-T/internal"
go build ./auth/... 2>&1
echo "BUILDEXIT=$?"
go test ./auth/... 2>&1
echo "TESTEXIT=$?"
