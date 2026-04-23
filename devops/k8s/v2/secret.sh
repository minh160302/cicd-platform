#!/bin/bash

if [ -z "$GITHUB_TOKEN" ]; then
    read -s "?Enter GitHub token: " GITHUB_TOKEN
    echo
    export GITHUB_TOKEN
fi

kubectl create secret generic github-secret --from-literal=GITHUB_TOKEN="$GITHUB_TOKEN"
