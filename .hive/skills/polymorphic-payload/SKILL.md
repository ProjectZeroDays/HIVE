---
name: polymorphic-payload
description: Invoke this skill for polymorphic encryption of payloads. Uses rotating keys, metamorphic code transformation, and environmental keying to evade signature-based detection.
mcps: []
hiveIntegration: true
consensusRequired: true
---

# Polymorphic Payload - Encryption & Delivery

Uses rotating keys, metamorphic code transformation, and environmental keying to evade signature-based detection for payload delivery.

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|---|---|---|
| Payload | Authorized test payloads only | Malware without authorization |
| Encryption | Consensus-approved algorithms | Weak or broken encryption |
| Delivery | Authorized delivery channels | Unauthorized distribution channels |

## HIVE Integration

**Agent Assignments:**
- `payload-delivery` - Primary payload operator
- `ml-engine` - Key generation and rotation analysis

## Encryption Methods

- **AES-GCM** - Standard authenticated encryption
- **XOR** - Lightweight obfuscation
- **Polymorphic** - Rotating keys with chain derivation
- **Environmental** - Key bound to target system characteristics

## Consensus Workflow

1. **Propose Payload Encryption** - Agent proposes encryption scheme
2. **Key Review** - Verify key management is secure
3. **Byzantine Consensus** - 2/3 majority before payload encryption
4. **Encrypt** - Apply polymorphic encryption
5. **Deliver** - Deliver encrypted payload through authorized channel

## Outputs

- Encrypted payload binary
- Key chain information
- Decryption routine
- Delivery verification
