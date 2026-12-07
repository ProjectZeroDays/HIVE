# Mode Switching Skill

## Purpose

Switch HIVE operation modes between Slow, Medium, Fast, and Aggressive with consensus validation and stealth configuration.

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|-------|---------|------------|
| Mode | Slow, Medium, Fast, Aggressive | Any undefined mode |
| Consensus | Required for all mode changes | Silent mode switching |
| TOR/DNS | Must be enabled in Slow/Medium | Can be disabled in Fast/Aggressive only |
| Rate limits | Must respect mode-specific limits | Bypassing rate limits without approval |

## HIVE Integration

**Agent Assignments:**
- `mode-controller` - Primary mode switching agent
- `queen` - Mode change approval authority

## Consensus Workflow

1. **Propose Mode Change** - Agent proposes new mode
2. **Risk Assessment** - Evaluate detection risk and operational impact
3. **Byzantine Consensus** - 2/3 majority required for mode change
4. **Apply** - Queen authorizes mode change
5. **Verify** - Confirm all settings applied correctly

## Mode Configurations

### Slow (Quiet/Stealth)
- Beacon interval: 3600s (1 hour)
- Max concurrent tasks: 1
- Proxy chains: 3
- TOR routing: Enabled
- DNS encryption: Enabled
- DNSSEC: Required
- Packet fragmentation: Enabled
- Decoy traffic: Enabled
- Risk tolerance: Low

### Medium (Quick/Careful)
- Beacon interval: 600s (10 minutes)
- Max concurrent tasks: 3
- Proxy chains: 2
- TOR routing: Enabled
- DNS encryption: Enabled
- DNSSEC: Required
- Packet fragmentation: Enabled
- Decoy traffic: Disabled
- Risk tolerance: Medium

### Fast (Visible/Efficient)
- Beacon interval: 120s (2 minutes)
- Max concurrent tasks: 6
- Proxy chains: 1
- TOR routing: Disabled
- DNS encryption: Enabled
- DNSSEC: Not required
- Packet fragmentation: Disabled
- Decoy traffic: Disabled
- Risk tolerance: High

### Aggressive (Visible/Obvious)
- Beacon interval: 30s
- Max concurrent tasks: 12
- Proxy chains: 0
- TOR routing: Disabled
- DNS encryption: Disabled
- DNSSEC: Not required
- Packet fragmentation: Disabled
- Decoy traffic: Disabled
- Risk tolerance: Extreme
