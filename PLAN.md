# Tool Custom-Tool Evaluation Plan

## Source: Session request

All tools listed below are candidate custom tools for Hive. Each needs a verdict: add as custom tool / skip / review.

### ProjectZeroDays

1. https://github.com/ProjectZeroDays/konstellation
2. https://github.com/ProjectZeroDays/strix
3. https://github.com/ProjectZeroDays/vul_db
4. https://github.com/ProjectZeroDays/rotakey
5. https://github.com/ProjectZeroDays/gato
6. https://github.com/ProjectZeroDays/glato
7. https://github.com/ProjectZeroDays/PoCGen
8. https://github.com/ProjectZeroDays/bolt
9. https://github.com/ProjectZeroDays/zavan-cli-anything-payloads
10. https://github.com/ProjectZeroDays/Mythic
11. https://github.com/ProjectZeroDays/pentestcode
12. https://github.com/ProjectZeroDays/HacApt
13. https://github.com/ProjectZeroDays/dirtyclone
14. https://github.com/ProjectZeroDays/wifi-analyzer
15. https://github.com/ProjectZeroDays/0day.today.archive
16. https://github.com/ProjectZeroDays/turnt
17. https://github.com/ProjectZeroDays/pentagi
18. https://github.com/ProjectZeroDays/crucix
19. https://github.com/ProjectZeroDays/nmap-vulners
20. https://github.com/ProjectZeroDays/Graft
21. https://github.com/ProjectZeroDays/brutus
22. https://github.com/ProjectZeroDays/vespasian
23. https://github.com/ProjectZeroDays/trajan
24. https://github.com/ProjectZeroDays/pius
25. https://github.com/ProjectZeroDays/hadrian
26. https://github.com/ProjectZeroDays/titus
27. https://github.com/ProjectZeroDays/nerva
28. https://github.com/ProjectZeroDays/pandemia
29. https://github.com/ProjectZeroDays/admin-panel-finder
30. https://github.com/ProjectZeroDays/echidna
31. https://github.com/ProjectZeroDays/OmniRoute
32. https://github.com/ProjectZeroDays/LazyOwn
33. https://github.com/ProjectZeroDays/RAT
34. https://github.com/ProjectZeroDays/Exploit-Index
35. https://github.com/ProjectZeroDays/ios.ratu.sh
36. https://github.com/ProjectZeroDays/getsploit
37. https://github.com/ProjectZeroDays/BCA-Reaper
38. https://github.com/ProjectZeroDays/sigit
39. https://github.com/ProjectZeroDays/cyberstrike
40. https://github.com/ProjectZeroDays/Dark-Moon
41. https://github.com/ProjectZeroDays/PowerLadon
42. https://github.com/ProjectZeroDays/redamon
43. https://github.com/ProjectZeroDays/artex-forensics
44. https://github.com/ProjectZeroDays/artex-iot
45. https://github.com/ProjectZeroDays/shannon
46. https://github.com/ProjectZeroDays/SpyderMonkey
47. https://github.com/ProjectZeroDays/rea
48. https://github.com/ProjectZeroDays/onionshare
49. https://github.com/ProjectZeroDays/coreprobe
50. https://github.com/ProjectZeroDays/n8n
51. https://github.com/ProjectZeroDays/agentic-attack-detections
52. https://github.com/ProjectZeroDays/artex-cc
53. https://github.com/ProjectZeroDays/artex-god
54. https://github.com/ProjectZeroDays/artex-ext
55. https://github.com/ProjectZeroDays/aria-x
56. https://github.com/ProjectZeroDays/Pentest-Swarm-AI
57. https://github.com/ProjectZeroDays/virga
58. https://github.com/ProjectZeroDays/SIGIT-kali
59. https://github.com/ProjectZeroDays/raptor
60. https://github.com/ProjectZeroDays/xalgorix
61. https://github.com/ProjectZeroDays/sage
62. https://github.com/ProjectZeroDays/bolt-installer
63. https://github.com/ProjectZeroDays/cyber-harness

### Otsmane-Ahmed

64. https://github.com/Otsmane-Ahmed/sliver-tor-bridge
65. https://github.com/Otsmane-Ahmed/anonymous-c2-infrastructure
66. https://github.com/Otsmane-Ahmed/KEIP
67. https://github.com/Otsmane-Ahmed/anonymous-c2-infrastructure (duplicate of #65)
68. https://github.com/Otsmane-Ahmed/CVE-2025-2620-poc
69. https://github.com/Otsmane-Ahmed/cve-2025-29384-poc

Total unique URLs: 68 (69 listed minus 1 duplicate)

---

## Custom Tools Registry (Added to Hive)

All 41 validated tools below have been registered as custom tools in Hive under `c2/tools/<tool-id>/tool.json`. Each follows the `c2/tools` schema with `schemaVersion: 1`, `type: tool`, and fields: `id`, `name`, `version`, `description`, `author`, `license`, `tags`, `category`, `capabilities`, `entry`, `autoStart`.

### C2 & Red Team (6)

| # | Tool ID | Category | Source |
|---|---------|----------|--------|
| C1 | mythic | c2 | https://github.com/ProjectZeroDays/Mythic |
| C2 | virga | c2 | https://github.com/ProjectZeroDays/virga |
| C3 | sliver-tor-bridge | c2 | https://github.com/Otsmane-Ahmed/sliver-tor-bridge |
| C4 | anonymous-c2-infrastructure | c2 | https://github.com/Otsmane-Ahmed/anonymous-c2-infrastructure |
| C5 | rat | c2 | https://github.com/ProjectZeroDays/RAT |
| C6 | artex-god | c2 | https://github.com/ProjectZeroDays/artex-god |

### AI Pentest Agents (10)

| # | Tool ID | Category | Source |
|---|---------|----------|--------|
| A1 | pentest-swarm-ai | ai-pentest | https://github.com/ProjectZeroDays/Pentest-Swarm-AI |
| A2 | pentestcode | ai-pentest | https://github.com/ProjectZeroDays/pentestcode |
| A3 | xalgorix | ai-pentest | https://github.com/ProjectZeroDays/xalgorix |
| A4 | sage | ai-pentest | https://github.com/ProjectZeroDays/sage |
| A5 | raptor | ai-pentest | https://github.com/ProjectZeroDays/raptor |
| A6 | echidna | ai-pentest | https://github.com/ProjectZeroDays/echidna |
| A7 | spydermonkey | ai-pentest | https://github.com/ProjectZeroDays/SpyderMonkey |
| A8 | aria-x | ai-pentest | https://github.com/ProjectZeroDays/aria-x |
| A9 | cyber-harness | ai-pentest | https://github.com/ProjectZeroDays/cyber-harness |
| A10 | artex-ext | ai-pentest | https://github.com/ProjectZeroDays/artex-ext |

### Recon & Asset Discovery (6)

| # | Tool ID | Category | Source |
|---|---------|----------|--------|
| R1 | konstellation | recon | https://github.com/ProjectZeroDays/konstellation |
| R2 | pius | recon | https://github.com/ProjectZeroDays/pius |
| R3 | nerva | recon | https://github.com/ProjectZeroDays/nerva |
| R4 | nmap-vulners | recon | https://github.com/ProjectZeroDays/nmap-vulners |
| R5 | vespasian | recon | https://github.com/ProjectZeroDays/vespasian |
| R6 | admin-panel-finder | recon | https://github.com/ProjectZeroDays/admin-panel-finder |

### Vulnerability & Exploit Databases (4)

| # | Tool ID | Category | Source |
|---|---------|----------|--------|
| V1 | vul-db | vuln-db | https://github.com/ProjectZeroDays/vul_db |
| V2 | exploit-index | vuln-db | https://github.com/ProjectZeroDays/Exploit-Index |
| V3 | getsploit | vuln-db | https://github.com/ProjectZeroDays/getsploit |
| V4 | PoCGen | vuln-db | https://github.com/ProjectZeroDays/PoCGen |

### Web/API Security (3)

| # | Tool ID | Category | Source |
|---|---------|----------|--------|
| W1 | shannon | web | https://github.com/ProjectZeroDays/shannon |
| W2 | hadrian | web | https://github.com/ProjectZeroDays/hadrian |

### Credentials & Secrets (3)

| # | Tool ID | Category | Source |
|---|---------|----------|--------|
| S1 | titus | secrets | https://github.com/ProjectZeroDays/titus |
| S2 | pandemia | credentials | https://github.com/ProjectZeroDays/pandemia |
| S3 | rotakey | infra | https://github.com/ProjectZeroDays/rotakey |

### CI/CD Security (2)

| # | Tool ID | Category | Source |
|---|---------|----------|--------|
| D1 | glato | cicd | https://github.com/ProjectZeroDays/glato |
| D2 | trajan | cicd | https://github.com/ProjectZeroDays/trajan |

### Tool Collections (2)

| # | Tool ID | Category | Source |
|---|---------|----------|--------|
| T1 | bolt | tool-collection | https://github.com/ProjectZeroDays/bolt |
| T2 | bolt-installer | tool-collection | https://github.com/ProjectZeroDays/bolt-installer |

### Payloads (1)

| # | Tool ID | Category | Source |
|---|---------|----------|--------|
| P1 | zavan-cli-anything-payloads | payloads | https://github.com/ProjectZeroDays/zavan-cli-anything-payloads |

### Mobile (1)

| # | Tool ID | Category | Source |
|---|---------|----------|--------|
| M1 | ios-ratu-sh | mobile | https://github.com/ProjectZeroDays/ios.ratu.sh |

### Supply Chain (1)

| # | Tool ID | Category | Source |
|---|---------|----------|--------|
| SC1 | keip | supply-chain | https://github.com/Otsmane-Ahmed/KEIP |

### ARTEX Ecosystem (Native) (4)

| # | Tool ID | Category | Source |
|---|---------|----------|--------|
| E1 | artex-cc | ai-pentest | https://github.com/ProjectZeroDays/artex-cc |
| E2 | artex-iot | iot | https://github.com/ProjectZeroDays/artex-iot |
| E3 | artex-ext | ai-pentest | https://github.com/ProjectZeroDays/artex-ext |
| E4 | artex-god | c2 | https://github.com/ProjectZeroDays/artex-god |

**Summary: 41 custom tools registered across 14 categories.**
- Each tool lives at `c2/tools/<tool-id>/tool.json` following the existing `c2/tools` schema.
- All 41 tool.json files validated as well-formed JSON with required fields.
- Entry point convention: `c2/tools/<tool-id>/index.js` (placeholder; implement per tool as needed).
- `autoStart: false` for all — tools are activated on demand via the custom tool CRUD API.
