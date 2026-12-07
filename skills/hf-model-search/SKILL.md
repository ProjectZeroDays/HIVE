---
name: hf-model-search
description: Invoke this skill for searching HuggingFace for abliterated LLMs (GGUF/MLX formats) compatible with host hardware and target OS. Downloads and configures models for execution via built-in Ollama or llama.cpp clients.
mcps: []
hiveIntegration: true
consensusRequired: true
---

# HuggingFace Model Search - Abliterated LLMs

Searches HuggingFace for abliterated (refusal-removed) LLMs in GGUF and MLX formats compatible with the host device's hardware resources and target OS. Downloads and configures models for execution via built-in Ollama or llama.cpp clients.

## Model Format Compatibility

| Format | Best For | Hardware Requirements | OS Support |
|---|---|---|---|
| GGUF | llama.cpp, Ollama | CPU + RAM (quantized) | Linux, Windows, macOS |
| MLX | Apple Silicon | Apple Silicon (M1/M2/M3) | macOS only |
| GGML | llama.cpp (legacy) | CPU + RAM | Linux, Windows |

## Hardware Compatibility Analysis

The AI decision engine analyzes:
- CPU architecture (x86_64, arm64, Apple Silicon)
- Available RAM (determines max model size)
- GPU availability (CUDA, Metal, Vulkan, CPU-only)
- Disk space (model storage)
- Target OS (Linux, Windows, macOS)

## Model Size Recommendations

| RAM Available | Recommended Model Size | Quantization |
|---|---|---|
| 8GB | 3B - 7B parameters | Q4_K_M |
| 16GB | 7B - 14B parameters | Q5_K_M |
| 32GB+ | 14B - 70B parameters | Q6_K |

## HIVE Integration

**Agent Assignments:**
- `ml-engine` - Model search, download, and training integration
- `worker` - Model download and configuration
- `provider` - LLM provider configuration (Ollama/llama.cpp)

## Consensus Workflow

1. **Propose Model Search** - Agent proposes model search criteria
2. **Hardware Analysis** - AI analyzes host resources and OS
3. **HF Search** - Search HuggingFace for compatible abliterated models
4. **Byzantine Consensus** - 2/3 majority before model download
5. **Download & Configure** - Download model, configure Ollama/llama.cpp
6. **Verify** - Test model execution and performance

## Outputs

- Compatible model list with hardware match scores
- Download URLs and model cards
- Ollama/llama.cpp configuration
- Model performance benchmarks

## Supported Providers

- **Ollama** - Built-in client for GGUF models
- **llama.cpp** - Built-in client for GGUF/GGML models
- **MLX** - Built-in client for Apple Silicon (macOS)
