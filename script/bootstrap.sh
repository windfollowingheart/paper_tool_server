#!/bin/bash
# export http_proxy=http://127.0.0.1:8888
# export https_proxy=http://127.0.0.1:8888

export MY_SERVICE_ENV="dev"

CURDIR=$(cd $(dirname $0); pwd)
BinaryName=hertz_service
echo "$CURDIR/bin/${BinaryName}"
exec $CURDIR/bin/${BinaryName}