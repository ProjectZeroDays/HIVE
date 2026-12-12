---
name: aikido-security
description: Invoke this skill for comprehensive security scanning using Aikido Security API. Performs SAST, SCA, secrets detection, and AI code security analysis. Can scan repositories, cloud configurations, and running applications.
hiveIntegration: true
consensusRequired: true
mcps: ScopeSentry, browser
---

# Aikido Security Integration

Provides comprehensive security scanning capabilities through the Aikido Security API. This skill enables HIVE to leverage industry-leading security tools for automated vulnerability detection and remediation guidance.

## Capabilities

### Static Analysis (SAST)

- **Code Vulnerabilities**: Detects SQL injection, XSS, SSRF, path traversal, and other code-level vulnerabilities
- **Security Anti-patterns**: Identifies insecure coding patterns and best practice violations
- **AI Code Security**: Analyzes AI-generated code for security risks and prompt injection vulnerabilities

### Software Composition Analysis (SCA)

- **Dependency Scanning**: Identifies vulnerable open-source dependencies and known CVEs
- **License Compliance**: Detects license conflicts and ensures compliance requirements
- **Supply Chain Analysis**: Examines the entire dependency tree for hidden risks

### Secrets Detection

- **API Keys**: Finds exposed API keys, tokens, and secrets in code
- **Credentials**: Detects database passwords, SSH keys, and authentication tokens
- **Cloud Credentials**: Identifies AWS, GCP, Azure, and other cloud service credentials

### Cloud Security

- **Infrastructure as Code**: Scans Terraform, CloudFormation, and other IaC templates
- **CSPM**: Detects misconfigurations in cloud environments (AWS, GCP, Azure)
- **Runtime Protection**: Monitors running applications for security anomalies

## Setup Requirements

To use this skill, configure the following environment variables:

| Variable | Description | Required |
|----------|-------------|----------|
| `AIKIDO_API_KEY` | Aikido API key from app.aikido.dev | Yes |
| `AIKIDO_API_URL` | API endpoint (default: https://api.aikido.dev) | No |

## HIVE Integration

**Agent Assignments:**
- `security-auditor` - Security scanning and analysis specialist
- `scan-ingest` - Ingests scan results and creates findings
- `worker` - Executes targeted vulnerability verification

## Scan Workflows

### Repository Scanning

1. Queue repository URL for scanning
2. Aikido performs comprehensive analysis
3. Results ingested as findings
4. Planner reviews and prioritizes issues

### Live Application Scanning

1. Configure target application endpoints
2. Run live security assessment
3. Identify runtime vulnerabilities
4. Collect evidence for findings

## Boundaries and Prohibitions

| Scope | Allowed | Prohibited |
|-------|---------|------------|
| Target | Authorized repositories, cloud accounts, production apps | Unauthorized systems, critical infrastructure |
| Auth | API keys from legitimate accounts | Credential theft, unauthorized access |
| Operations | Vulnerability scanning, configuration analysis | Active exploitation, privilege escalation, DoS attacks |

## Outputs

- Vulnerability findings with severity ratings (Critical/High/Medium/Low)
- Remediation guidance and fix suggestions
- Compliance reports and license analysis
- Attack surface assessment
- Evidence artifacts for findings

## API References

- [Aikido API Docs](https://aikido.dev/docs/api)
- [API Key Management](https://app.aikido.dev/settings/api)
- [Scanning Documentation](https://aikido.dev/docs/scanning)