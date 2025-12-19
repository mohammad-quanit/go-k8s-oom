#!/bin/bash

echo "Building Docker image..."
docker build -t oom-test:latest .

echo "Deploying to Kubernetes..."
kubectl apply -f k8s-job.yaml

echo "Monitoring job status..."
kubectl get jobs -w
