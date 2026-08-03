#!/bin/bash
export GOROOT=$HOME/go-sdk
export PATH=$GOROOT/bin:$HOME/go/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
cd "/mnt/c/Users/Marhaba Tech/Desktop/Projectss/Project-T/internal"
gofmt -w enrichment/enrichment.go
echo "FMT_DONE"
