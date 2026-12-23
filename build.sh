#!/bin/sh
# Runs all tests and builds the programs and the zip package into dist/, using only Docker.
set -eu
cd "$(dirname "$0")"
docker build --target artifact --output type=local,dest=dist .
ls -lR dist
