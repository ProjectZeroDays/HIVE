---
name: web-scraping
description: Invoke this skill for web scraping and data extraction from websites under authorized engagement. Extracts structured data from HTML pages, handles JavaScript rendering, and respects robots.txt and rate limits.
mcps: []
hiveIntegration: true
consensusRequired: true
---

# Web Scraping Skill

Under an **authorized** engagement, use web scraping to extract data from target websites.

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|-------|---------|------------|
| Target | Authorized websites and domains only | Unauthorized websites, personal data |
| Rate | Consensus-approved rate limits | High-frequency scraping, DoS |
| Data | Publicly available data only | Private data, credentials, PII |

## HIVE Integration

**Agent Assignments:**
- `web-scraping-agent` - Primary web scraping agent
- `scan-ingest` - Ingest scraped data into findings

## Outputs

- Extracted data in structured format
- Page metadata
- Links and resources found
- Screenshot evidence (if configured)
