# Validation Strategy: "Dogfooding" on Open Source

Since you are an individual without a corporate test environment, we will use **Public Open Source Repositories** as our "Lab".

## Why this is Practical
Open Source projects have the same structure as corporate ones:
*   They use Go/Python/JS.
*   They have multiple packages.
*   They often use Terraform or Docker.
*   They have thousands of PRs we can "replay".

## The Plan
We will clone a few high-quality repos locally (I have already started cloning `hugo` as a test case) and run our analyzer against *past* PRs.

### Target Repositories
1.  **Application Logic**: `gohugoio/hugo` (Complex Go app, many internal dependencies).
2.  **Infrastructure**: `hashicorp/terraform-provider-aws` (Heavy on resource definitions).
3.  **Microservices**: `GoogleCloudPlatform/microservices-demo` (Perfect for tracing calls between services).

### Practical Workflow
1.  Clone `hugo`.
2.  Pick a merged PR (e.g., "Refactor image processing").
3.  Checkout the `base` commit (Before the PR). -> Run Scan.
4.  Checkout the `head` commit (After the PR). -> Run Scan.
5.  Diff the graphs.
6.  **Verify**: Does our tool report the same impact that the PR comments described?

This allows you to build a "Portfolio of Success" (e.g., "We correctly identified that changing X broke Y in Hugo PR #1234") without needing a single paying customer yet.
