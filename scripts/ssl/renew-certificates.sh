#!/bin/bash
if [[ "$@" == *"--force"* ]]; then
  echo "Force renewal executed"
  exit 0
fi
exit 1
