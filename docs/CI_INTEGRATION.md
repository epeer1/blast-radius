# CI/CD Integration Examples

## GitHub Actions

Create `.github/workflows/pr-analysis.yml`:

```yaml
name: PR Impact Analysis

on:
  pull_request:
    types: [opened, synchronize]

jobs:
  analyze:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
        with:
          fetch-depth: 0
      
      - name: Download PR Impact Analyzer
        run: |
          wget https://github.com/YOUR-ORG/pr-impact-analyzer/releases/latest/download/pr-impact-analyzer-linux-amd64
          chmod +x pr-impact-analyzer-linux-amd64
      
      - name: Analyze PR
        env:
          OPENAI_API_KEY: ${{ secrets.OPENAI_API_KEY }}
        run: |
          ./pr-impact-analyzer-linux-amd64 . \
            --diff ${{ github.event.pull_request.head.sha }} \
            --provider openai \
            --api-key $OPENAI_API_KEY \
            > analysis.txt
      
      - name: Comment on PR
        uses: actions/github-script@v6
        with:
          script: |
            const fs = require('fs');
            const analysis = fs.readFileSync('analysis.txt', 'utf8');
            github.rest.issues.createComment({
              issue_number: context.issue.number,
              owner: context.repo.owner,
              repo: context.repo.repo,
              body: '## 🧠 AI Impact Analysis\n\n```\n' + analysis + '\n```'
            });
```

**Setup:**
1. Add `OPENAI_API_KEY` to repository secrets
2. Commit the workflow file
3. Analysis runs automatically on every PR

## GitLab CI

Create `.gitlab-ci.yml`:

```yaml
pr-analysis:
  stage: test
  image: golang:1.21
  before_script:
    - wget https://github.com/YOUR-ORG/pr-impact-analyzer/releases/latest/download/pr-impact-analyzer-linux-amd64
    - chmod +x pr-impact-analyzer-linux-amd64
  script:
    - ./pr-impact-analyzer-linux-amd64 . --diff $CI_COMMIT_SHA --provider openai --api-key $OPENAI_API_KEY
  only:
    - merge_requests
```

**Setup:**
1. Add `OPENAI_API_KEY` as CI/CD variable
2. Commit the config file

## Jenkins

```groovy
pipeline {
    agent any
    
    environment {
        OPENAI_API_KEY = credentials('openai-api-key')
    }
    
    stages {
        stage('Analyze PR') {
            steps {
                sh '''
                    wget https://github.com/YOUR-ORG/pr-impact-analyzer/releases/latest/download/pr-impact-analyzer-linux-amd64
                    chmod +x pr-impact-analyzer-linux-amd64
                    ./pr-impact-analyzer-linux-amd64 . --diff ${GIT_COMMIT} --provider openai --api-key ${OPENAI_API_KEY}
                '''
            }
        }
    }
}
```

## Azure DevOps

```yaml
trigger:
  - main

pool:
  vmImage: 'ubuntu-latest'

steps:
- task: Bash@3
  inputs:
    targetType: 'inline'
    script: |
      wget https://github.com/YOUR-ORG/pr-impact-analyzer/releases/latest/download/pr-impact-analyzer-linux-amd64
      chmod +x pr-impact-analyzer-linux-amd64
      ./pr-impact-analyzer-linux-amd64 . --diff $(Build.SourceVersion) --provider openai --api-key $(OPENAI_API_KEY)
  env:
    OPENAI_API_KEY: $(OPENAI_API_KEY)
```
