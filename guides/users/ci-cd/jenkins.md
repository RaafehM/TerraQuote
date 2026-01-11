# Jenkins

## Workflow Highlights

- Uses `--format jenkins` for console-friendly output.
- Works well in a scripted pipeline with shared library steps.
- Cache pricing data ahead of time or download from artifact storage.

## Example (Scripted Pipeline)

See `examples/jenkins/Jenkinsfile`.

Key stages:

```groovy
stage('Build') {
  sh 'go build -o bin/terraquote ./cmd/terraquote'
}
stage('Plan') {
  sh '''
    terraform plan -out=plan.out
    terraform show -json plan.out > plan.json
  '''
}
stage('Estimate') {
  sh './bin/terraquote estimate plan.json --format jenkins --threshold-percentage 15'
}
```

## Tips

- Use Jenkins credentials binding for storage config if downloading cache.
- Archive `plan.json` and estimation output as build artifacts.
- Add thresholds to fail builds when costs exceed limits.

