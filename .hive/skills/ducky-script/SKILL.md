---
name: ducky-script
description: Invoke this skill for encoding Ducky Script for Hak5 Rubber Ducky and O.MG cable implants. Converts human-readable keystroke scripts into binary inject.bin format for HID injection attacks.
mcps: []
hiveIntegration: true
consensusRequired: true
---

# Ducky Script Encoder - Hak5/O.MG Implant Encoding

Encodes Ducky Script for Hak5 Rubber Ducky and O.MG cable implants, converting human-readable keystroke scripts into binary inject.bin format for HID injection attacks.

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|---|---|---|
| Target | Authorized systems for physical access testing | Unauthorized systems, public computers |
| Payload | Authorized keystroke sequences only | Malicious payloads without authorization |
| Deployment | Physical access testing with consent | Unauthorized device deployment |

## HIVE Integration

**Agent Assignments:**
- `ducky-encoder` - Primary Ducky script encoder
- `payload-delivery` - Payload delivery to implant devices

## Consensus Workflow

1. **Propose Ducky Script** - Agent proposes keystroke injection script
2. **Payload Review** - Verify script contents are authorized
3. **Byzantine Consensus** - 2/3 majority before encoding
4. **Encode** - Convert script to inject.bin format
5. **Deploy** - Load onto Hak5/O.MG implant device

## Outputs

- Binary inject.bin file
- Encoded keystroke sequence
- Device deployment instructions
- Execution logs

## Supported Commands

- `DELAY <ms>` - Pause execution
- `STRING <text>` - Type text
- `PRINT <text>` - Type text (alias for STRING)
- `GUI r` - Windows+R (run dialog)
- `CTRL ALT DELETE` - Key combinations
- `ENTER`, `ESC`, `TAB`, `SPACE`, etc.
- `DEFAULTDELAY <ms>` - Set default delay
- `REM <comment>` - Comments

## Example

```
REM OpenFable Ducky Script
DELAY 3000
GUI r
DELAY 500
STRING cmd
DELAY 500
ENTER
DELAY 1000
STRING whoami
ENTER
```
