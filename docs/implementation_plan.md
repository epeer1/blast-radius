# PR Change-Impact Analyzer - Implementation Plan

## Goal
Build a B2B Micro-SaaS decision-support tool that analyzes Pull Requests to detect impact on services, APIs, and infrastructure. It provides a human-readable "Blast Radius" report to help managers and leads assess risk effectively.

## Commercial Strategy: Why They Buy (vs. Build)
We are selling **Maintenance as a Service**, not just software.
*   **The Problem**: Internal "impact scripts" rot. They break when Terraform upgrades, when new languages are added, or when the author leaves.
*   **Our Solution**: An "Evergreen" parser engine that supports:
    *   Multi-Language (Go, Python, JS, Java).
    *   Multi-Cloud (AWS, GCP, Azure, K8s).
    *   Latest standards (Terraform providers, gRPC, GraphQL).
*   **The Value**: "Don't waste expensive engineering hours maintaining a parser. Buy the specialist tool that evolves with your stack."

## Innovation Strategy: Hybrid Intelligence (AI)
We will use AI, but strategically.
*   **Why not GPU/TPU?** Our problem is "Graph Traversal", which is CPU-bound and very fast for codebases. GPUs are for matrix math (training models). Using them would just burn money.
*   **The Killer Feature**: **"Deterministic Accuracy + Generative Explanation"**.
    *   **The Engine (Tree-sitter)**: Finds the *exact* dependency. ("Line 50 calls Service B"). **100% Truth.**
    *   **The Agent (LLM)**: Explains the *risk* like a human. ("Since Service B is critical, this change might cause a P0 outage.").
    *   *Competitors*: They either do regex (dumb) or pure AI (hallucinates). We do **Verified AI**.

## Architecture (Revised: Agentic CLI)


We will focus purely on the **Intelligent CLI** that runs in CI. No hosted dashboard is required for the MVP. The "Product" is the **PR Comment**.

1.  **The Agentic CLI (The Product)**
    *   **Role**: Runs inside the customer's CI/CD.
    *   **Tech**: Go (Golang) + Tree-sitter + (Optional) LLM API integration.
    *   **Workflow**:
        1.  **Analyze**: Parse files to build the dependency graph.
        2.  **Reason**: (Agentic Step) Compare the *Nature* of the change vs. the *Criticality* of the impact.
        3.  **Report**: Post a rich Markdown comment to the PR.
    *   **Output**: 
        *   PR Comment (Risk Summary & Impact Table).
        *   HTML Artifact (Self-contained interactive graph, uploaded to GitHub Artifacts code).

## Detection Logic (The "Physics" of the Tool)

### 1. Infrastructure Impact
We focus on **risk**. Not all infra changes are equal.

*   **Critical (Stateful & Destructive)**:
    *   Modifying/Deleting Databases (RDS, CloudSQL, DynamoDB).
    *   Modifying Storage (S3 Buckets, PersistentVolumes).
    *   *Detection*: Terraform `resource "aws_db_instance"`, K8s `PersistentVolumeClaim`.
*   **High (Security & Networking)**:
    *   IAM Policy changes (expanding scope).
    *   Security Group / Firewall rules (opening ports).
    *   Load Balancer listener changes.
    *   *Detection*: Terraform `aws_iam_policy`, `aws_security_group`.
*   **Medium (Compute & Config)**:
    *   Changing instance types.
    *   Modifying Auto-scaling limits.
    *   Environment variable updates.

### 2. Deep Call Graph & Reachability Analysis (The "Deep Understanding")
We move beyond simple "file imports". We prove *reachability*.

*   **Step 1: Identify Changed Functions (The Source)**
    *   Use Tree-sitter to identify which *functions* or *methods* were modified in the PR.
    *   *Example*: User changed logic inside `CalculateTax()`.

*   **Step 2: Trace the Call Graph (The Path)**
    *   Build a local call graph: Who calls `CalculateTax()`? What does `CalculateTax()` call?
    *   *Forward Trace*: Does `CalculateTax()` eventually call `db.Exec(...)` or `http.Post(...)`?
    *   *Reverse Trace*: Is `CalculateTax()` exported? Is it part of a public API handler?

*   **Step 3: Detect Exit Points (The Impact)**
    *   **DB Impact**: If the change reaches a SQL query or ORM call.
    *   **Service Impact**: If the change reaches an HTTP Client call targeting "Service B".
    *   **API Impact**: If the change is within a function wired to an HTTP Route (e.g., `POST /checkout`).

*   **The "So What?" Output**:
    *   Instead of "Service A changed", we say:
    *   *"You modified `CalculateTax`. This function is part of the `POST /checkout` flow and creates a dependency on `Tax-Service` via HTTP."*

## User Interface & Output

### The "Agentic" Report (PR Comment)
The CLI will generate a comment formatted for decision-makers:

> **PR Impact Analysis** 🛡️
>
> **Risk Level**: 🔴 CRITICAL
> *Reason: This PR modifies the `payment-db` schema which is a critical dependency for `checkout-service`.*
>
> **Impacted Components**:
> | Component | Type | Risk | Reason |
> | :--- | :--- | :--- | :--- |
> | `payment-db` | Infra (RDS) | Critical | Schema Change |
> | `checkout-service` | Service | High | API Dependency |
>
> [View Interactive Graph (HTML Artifact)](link-to-artifact)

### Export
*   **Self-Contained HTML**: A single `.html` file containing the visual graph (powered by a JS library like logic embedded in the file). No server needed.

## Development Phases

### Phase 1: The Core Scanner
*   Setup Go project.
*   Implement Terraform parsing (detecting resources).
*   Implement basic HTTP client detection.
*   Graph Data Structure definition.

### Phase 2: The Agentic Logic
*   Build the "Diff" logic: `Graph(Base) vs Graph(Head)`.
*   Implement the "Risk Scorer" (Critical/High/Medium rules).
*   Format output as Markdown.

### Phase 3: The Artifacts
*   Generate the standalone HTML report (embedded JS).
*   Implement GitHub Actions integration (posting comment).
