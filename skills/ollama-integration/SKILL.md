---
name: ollama-integration
description: Invoke this skill for local LLM execution via built-in Ollama or llama.cpp clients. Manages model lifecycle, GPU acceleration, context window optimization, and inference routing.
mcps: []
hiveIntegration: true
consensusRequired: false
---

# Ollama/llama.cpp Integration - Local LLM Execution

Manages local LLM execution through built-in Ollama or llama.cpp clients with GPU acceleration, context window optimization, and inference routing.

## Supported Clients

| Client | Formats | Best For | OS |
|---|---|---|---|
| Ollama | GGUF | Easy model management, API server | Linux, Windows, macOS |
| llama.cpp | GGUF, GGML | Maximum performance, CPU/GPU optimization | Linux, Windows, macOS |

## Capabilities

- Model download from HuggingFace (abliterated models)
- GPU acceleration (CUDA, Metal, Vulkan, CPU-only)
- Context window optimization (4K - 128K+)
- Inference routing (task-specific model selection)
- Concurrent model execution
- Performance monitoring and benchmarking

## HIVE Integration

**Agent Assignments:**
- `provider` - LLM provider configuration and routing
- `ml-engine` - Model training and deployment
- `worker` - Inference execution for tasks

## Outputs

- Model API endpoints (Ollama: localhost:11434)
- Inference performance metrics
- Context window utilization
- GPU/CPU usage statistics
- Model routing configuration
