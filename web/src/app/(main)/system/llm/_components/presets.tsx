"use client";
// hive-providers: preset picker for the profile form. Free-only entries are
// pinned to their free route so a saved key cannot silently start billing.
import * as React from "react";

import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";

export type PresetFormat = "anthropic" | "openai";

// The shape a preset picker hands to the profile form (see ProviderPresets.onPick).
export type ProviderPreset = { name: string; format: PresetFormat; baseUrl: string; model: string };

export type Preset = {
  id: string;
  label: string;
  format: PresetFormat;
  baseUrl: string;
  freeOnly: boolean;
  models: string[];
  note?: string;
};

export const PRESETS: Preset[] = [
  {
    id: "numes",
    label: "Numes",
    format: "openai",
    baseUrl: "https://api.numes.ai/api/v1",
    freeOnly: true,
    models: ["deepseek/deepseek-v4.1-flash", "z-ai/glm-5.3", "z-ai/glm-5.3-flash"],
    note: "marketplace gateway, free route only",
  },
  {
    id: "abliteration",
    label: "Abliteration",
    format: "openai",
    baseUrl: "https://api.abliteration.ai/v1",
    freeOnly: false,
    models: ["abliterated-model"],
    note: "uncensored; also serves Anthropic shape",
  },
  {
    id: "venice",
    label: "Venice",
    format: "openai",
    baseUrl: "https://api.venice.ai/api/v1",
    freeOnly: false,
    models: ["venice-uncensored", "qwen3-235b"],
    note: "private inference",
  },
  {
    id: "openrouter-free",
    label: "OpenRouter (free)",
    format: "openai",
    baseUrl: "https://openrouter.ai/api/v1",
    freeOnly: true,
    models: ["openrouter/free"],
    note: "free models only",
  },
  {
    id: "zai",
    label: "Z.ai (pay as you go)",
    format: "openai",
    baseUrl: "https://api.z.ai/api/paas/v4",
    freeOnly: false,
    models: ["glm-5.4", "glm-5.1"],
    note: "PAYG endpoint",
  },
  {
    id: "zai-coding",
    label: "Z.ai (Coding Plan)",
    format: "openai",
    baseUrl: "https://api.z.ai/api/coding/paas/v4",
    freeOnly: false,
    models: ["glm-5.4", "glm-5.1"],
    note: "plan keys only work here",
  },
  {
    id: "xiaomi",
    label: "Xiaomi MiMo",
    format: "openai",
    baseUrl: "https://api.xiaomimimo.com/v1",
    freeOnly: false,
    models: ["mimo-v2.6-pro", "mimo-v2.5-pro"],
  },
  {
    id: "kimi-coding",
    label: "Kimi (subscription)",
    format: "openai",
    baseUrl: "https://api.kimi.com/coding/v1",
    freeOnly: false,
    models: ["k3", "k3-256k"],
    note: "Kimi Code keys only",
  },
  {
    id: "kimi",
    label: "Kimi (developer)",
    format: "openai",
    baseUrl: "https://api.moonshot.ai/v1",
    freeOnly: false,
    models: ["kimi-k2.7-code", "kimi-k2.6"],
    note: "pay per token",
  },
  {
    id: "openai",
    label: "OpenAI",
    format: "openai",
    baseUrl: "https://api.openai.com/v1",
    freeOnly: false,
    models: ["gpt-6", "gpt-6-mini"],
  },
  {
    id: "anthropic",
    label: "Anthropic",
    format: "anthropic",
    baseUrl: "https://api.anthropic.com/v1",
    freeOnly: false,
    models: ["claude-opus-4-6", "claude-sonnet-4-6"],
    note: "Messages shape",
  },
  {
    id: "google",
    label: "Google",
    format: "openai",
    baseUrl: "https://generativelanguage.googleapis.com/v1beta/openai",
    freeOnly: false,
    models: ["gemini-3-pro", "gemini-3-flash"],
  },
  {
    id: "hf",
    label: "Hugging Face",
    format: "openai",
    baseUrl: "https://router.huggingface.co/v1",
    freeOnly: false,
    models: ["Qwen/Qwen3-Coder-30B-A3B-Instruct"],
    note: "router",
  },
  {
    id: "copilot",
    label: "GitHub Copilot",
    format: "openai",
    baseUrl: "https://api.githubcopilot.com",
    freeOnly: false,
    models: ["gpt-5.4", "claude-sonnet-4-6"],
    note: "fresh ghu_ token, expires ~30 min",
  },
  {
    id: "alibaba",
    label: "Alibaba DashScope",
    format: "openai",
    baseUrl: "https://dashscope-intl.aliyuncs.com/compatible-mode/v1",
    freeOnly: false,
    models: ["qwen3-max", "qwen3-coder-plus"],
    note: "international",
  },
];

// Free-only providers: keep the model on the free route.
export function freeModel(p: Preset, model: string): string {
  if (!p.freeOnly) return model;
  if (p.id === "openrouter-free") return "openrouter/free";
  return model.endsWith(":free") ? model : `${model}:free`;
}

export function ProviderPresets({ onPick }: { onPick: (v: ProviderPreset) => void }) {
  const [id, setId] = React.useState("");
  const picked = PRESETS.find((p) => p.id === id);

  return (
    <div className="grid gap-2 rounded-lg border border-dashed p-3">
      <Label className="text-sm">Preset</Label>
      <Select
        value={id}
        onValueChange={(v) => {
          setId(v);
          const p = PRESETS.find((x) => x.id === v);
          if (!p) return;
          onPick({
            name: p.label,
            format: p.format,
            baseUrl: p.baseUrl,
            model: freeModel(p, p.models[0]),
          });
        }}
      >
        <SelectTrigger>
          <SelectValue placeholder="Pick a provider to fill the form" />
        </SelectTrigger>
        <SelectContent>
          {PRESETS.map((p) => (
            <SelectItem key={p.id} value={p.id}>
              {p.label}
              {p.freeOnly ? " · free only" : ""}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      {picked?.note && <p className="text-muted-foreground text-xs">{picked.note}</p>}
      {picked?.freeOnly && (
        <p className="text-muted-foreground text-xs">
          Free route pinned: this will call <code className="font-mono">{freeModel(picked, picked.models[0])}</code>.
        </p>
      )}
      <p className="text-muted-foreground text-xs">
        Fills the fields only. Paste the key, press <b>Test connection</b>, then <b>Create</b>.
      </p>
    </div>
  );
}
