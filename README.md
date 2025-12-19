# OOM Test Project

This project reproduces Out of Memory (OOM) killed issues in Kubernetes pods. (Intended for testing a feature)

## What it does:
- Generates a CSV file with 100,000 columns and 1,000 rows
- Reads the entire file into memory in a single thread
- Runs as a Kubernetes Job with memory limits to trigger OOM

## Usage:

1. **Build and run locally:**
   ```bash
   cd /Users/mquanit/Desktop/Projects/GoApps/oom-test
   go run .
   ```

2. **Deploy to Kubernetes:**
   ```bash
   ./deploy.sh
   ```

3. **Monitor the job:**
   ```bash
   kubectl get pods
   kubectl describe pod <pod-name>
   kubectl logs <pod-name>
   ```

## Expected Result:
The pod should be killed with OOMKilled status due to exceeding the 512Mi memory limit.

## Cleanup:
```bash
kubectl delete job oom-test-job
```
