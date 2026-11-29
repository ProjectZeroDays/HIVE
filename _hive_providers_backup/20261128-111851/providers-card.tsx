"use client";
// hive-providers: provider keys. Free-only entries stay on their free route.
import { useEffect, useState } from "react";

type P = {
  id: string; label: string; free_only: boolean; models: string[];
  note?: string; has_key: boolean; key_hint?: string; model?: string; base_url: string;
};

export default function ProvidersCard() {
  const [items, setItems] = useState<P[]>([]);
  const [def, setDef] = useState("");
  const [keys, setKeys] = useState<Record<string, string>>({});
  const [models, setModels] = useState<Record<string, string>>({});
  const [status, setStatus] = useState<Record<string, string>>({});

  const load = async () => {
    const r = await fetch("/api/providers");
    if (!r.ok) return;
    const d = await r.json();
    setItems(d.providers ?? []);
    setDef(d.default ?? "");
    const m: Record<string, string> = {};
    for (const p of d.providers ?? []) if (p.model) m[p.id] = p.model;
    setModels(m);
  };
  useEffect(() => { load(); }, []);

  const act = async (id: string, action: "test" | "save") => {
    setStatus((s) => ({ ...s, [id]: action === "test" ? "testing..." : "saving..." }));
    const r = await fetch(`/api/providers/${id}${action === "test" ? "/test" : ""}`, {
      method: action === "test" ? "POST" : "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ key: keys[id] ?? "", model: models[id] ?? "" }),
    });
    const d = await r.json().catch(() => ({}));
    setStatus((s) => ({ ...s, [id]: r.ok ? `ok -> ${d.model ?? ""}` : d.error ?? "failed" }));
    if (r.ok && action === "save") { setKeys((k) => ({ ...k, [id]: "" })); load(); }
  };

  return (
    <section className="rounded-xl border border-neutral-800 p-5">
      <h2 className="text-lg font-semibold">Model providers</h2>
      <p className="mt-1 text-sm text-neutral-400">
        Keys are stored on this host at mode 0600. Free-only entries are pinned to their free route.
      </p>
      <div className="mt-4 space-y-4">
        {items.map((p) => (
          <div key={p.id} className={`rounded-lg border p-4 ${p.id === def ? "border-emerald-700" : "border-neutral-800"}`}>
            <div className="flex items-center justify-between gap-3">
              <div>
                <div className="font-medium">
                  {p.label}
                  {p.id === def && <span className="ml-2 rounded bg-emerald-900/60 px-2 py-0.5 text-xs text-emerald-300">default</span>}
                  {p.free_only && <span className="ml-2 rounded bg-sky-900/60 px-2 py-0.5 text-xs text-sky-300">free only</span>}
                </div>
                <div className="text-xs text-neutral-500">{p.base_url}</div>
                {p.note && <div className="text-xs text-amber-500/80">{p.note}</div>}
              </div>
              {p.has_key && <span className="text-xs text-neutral-400">{p.key_hint}</span>}
            </div>
            <div className="mt-3 flex flex-wrap gap-2">
              <input
                type="password" placeholder={p.has_key ? "replace key" : "paste api key"}
                value={keys[p.id] ?? ""}
                onChange={(e) => setKeys((k) => ({ ...k, [p.id]: e.target.value }))}
                className="min-w-64 flex-1 rounded border border-neutral-700 bg-neutral-900 px-3 py-2 text-sm"
              />
              <select
                value={models[p.id] ?? ""}
                onChange={(e) => setModels((m) => ({ ...m, [p.id]: e.target.value }))}
                className="rounded border border-neutral-700 bg-neutral-900 px-3 py-2 text-sm"
              >
                {p.models.map((m) => <option key={m} value={m}>{m}</option>)}
              </select>
              <button onClick={() => act(p.id, "test")} className="rounded border border-neutral-700 px-3 py-2 text-sm">Test</button>
              <button onClick={() => act(p.id, "save")} className="rounded bg-neutral-100 px-3 py-2 text-sm text-neutral-900">Save</button>
            </div>
            {status[p.id] && <div className="mt-2 text-xs text-neutral-400">{status[p.id]}</div>}
          </div>
        ))}
      </div>
    </section>
  );
}
