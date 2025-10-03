#!/bin/bash
set -e
set -o pipefail


eval $(minikube docker-env) 
docker build -t my-user-service:latest .

kubectl apply -f k8s/
kubectl get pods