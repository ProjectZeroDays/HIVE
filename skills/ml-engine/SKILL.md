---
name: ml-engine
description: Invoke this skill for continual AI training and improvement under authorized engagement. The ML engine continuously learns from engagement results, retrains models on verified findings, and improves agent effectiveness over time. Requires consensus approval before model updates.
mcps: ScopeSentry
---

# ML Engine - Continual AI Training and Improvement

The ML engine enables HIVE to continually train and improve its AI capabilities based on engagement results, verified findings, and agent performance metrics.

## Boundaries and prohibitions

| Scope | Allowed | Prohibited |
|---|---|---|
| Training data | Engagement results, verified findings, agent performance metrics | Personal data, credentials, secrets from unauthorized systems |
| Model updates | Consensus-approved model retraining | Unauthorized model deployment |
| Data sources | HIVE internal data, engagement evidence | External training data without approval |

## HIVE Integration

**Agent Assignments:**
- `planner` - ML training cycle planning and model versioning
- `worker` - Training data collection and feature extraction
- `retester` - Model validation and effectiveness verification

## ML Engine Workflow

1. **Collect Data** - Worker collects engagement results and verified findings
2. **Feature Extraction** - Extract relevant features from findings and agent traces
3. **Model Training** - Train new model versions on verified data
4. **Validation** - Retester validates model performance on hold-out data
5. **Deployment** - Queen authorizes model deployment via consensus
6. **Monitoring** - Continuous monitoring of model drift and effectiveness

## Outputs

- Trained ML model versions
- Model performance metrics
- Feature importance reports
- Training data summaries
- Model validation results

## Consensus Workflow

1. **Propose Training** - Worker proposes ML training cycle
2. **Data Review** - Verify training data is authorized and clean
3. **Byzantine Consensus** - 2/3 majority for model updates
4. **Train** - Execute training cycle
5. **Validate** - Retester confirms model improvement
6. **Deploy** - Queen authorizes model deployment
