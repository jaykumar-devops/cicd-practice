# cicd-practice

A small Go web service (a notes API with PostgreSQL) used to practise CI/CD and
DevSecOps with GitHub Actions and Docker.

## Pipeline (`.github/workflows/ci.yml`)

| Job | Tool | What it does | When it runs |
|---|---|---|---|
| build-and-test | go build, go test | Compiles the code and runs the tests | push, pull request |
| lint | golangci-lint | Finds code quality problems, such as unchecked errors | push, pull request |
| secrets-scan | gitleaks | Finds leaked passwords and tokens | push, pull request |
| image-scan | Trivy | Finds known vulnerabilities in the Docker image | push, pull request |
| docker | Docker Buildx | Builds the image and pushes it to Docker Hub | push to main, after all checks pass |
| deploy | Docker Compose | Deploys on a self-hosted runner | only if the repository variable DEPLOY_ENABLED is true |

## Rules for the main branch

- Changes go in only through a pull request.
- Four checks must pass before merging: build-and-test, lint, secrets-scan, image-scan.

## Run it locally

    go test ./...
    docker build -t cicd-practice .

## What I learned
I learned new things with the github and pull request and merge and so on.


## Security Gate

Every build is scanned with Trivy before the image is pushed.

- The pipeline stops if it finds HIGH or CRITICAL problems that have a fix.
- The scanner is pinned to version 0.69.3 and its digest.
- Gitleaks also checks the code for leaked secrets.

I learned that security checks should run before release, not after.
