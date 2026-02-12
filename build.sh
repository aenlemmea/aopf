#!/usr/bin/env bash

GOOS=windows GOARCH=amd64 go build -ldflags="-H windowsgui" -o aopf.exe ./cmd
cp aopf.exe /media/sf_Own/
