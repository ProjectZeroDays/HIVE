"use client";

import * as React from "react";
import { toast } from "sonner";

import {
  DownloadIcon,
  FileTextIcon,
  PlusIcon,
  RefreshCwIcon,
  Trash2Icon,
  UploadIcon,
} from "lucide-react";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";

import { api } from "@/lib/api";
import type { Agent, MCPServer, SkillItem, Tool } from "@/lib/types";

const useState = React.useState;

type ExtType = "skill" | "custom-tool" | "mcp" | "agent";

type ExtItem = {
  id: string;
  type: ExtType;
  name: string;
  version: string;
  source: string; // local | upload | template | github
  enabled: boolean;
  description?: string;
};

const TYPE_LABEL: Record<ExtType, string> = {
  skill: "Skill",
  "custom-tool": "Custom tool",
  mcp: "MCP server",
  agent: "Agent",
};

const TYPE_ICON: Record<ExtType, React.ElementType> = {
  skill: FileTextIcon,
  "custom-tool": PlusIcon,
  mcp: DownloadIcon,
  agent: RefreshCwIcon,
};

function blankVersion(): string {
  return "1.0.0";
}

export default function ExtensibilityPage() {
  const [items, setItems] = useState<ExtItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [installOpen, setInstallOpen] = useState(false);
  const [installType, setInstallType] = useState<ExtType>("skill");
  const [installPath, setInstallPath] = useState<"upload" | "paste" | "template">("upload");

  // upload path
  const [uploadFile, setUploadFile] = useState<File | null>(null);
  const [uploading, setUploading] = useState(false);

  // paste path
  const [pasteKind, setPasteKind] = useState<"custom-tool" | "mcp" | "agent">("custom-tool");
  const [pasteConfig, setPasteConfig] = useState("");
  const [pasting, setPasting] = useState(false);

  // template path
  const [templateKind, setTemplateKind] = useState<"skill" | "custom-tool" | "mcp" | "agent">("skill");
  const [templateName, setTemplateName] = useState("");
  const [templateDesc, setTemplateDesc] = useState("");
  const [templating, setTemplating] = useState(false);

  useState<() => void>(() => () => {});

  // ── Load ────────────────────────────────────────────────────────────────
  const load = React.useCallback(() => {
    setLoading(true);
    const skillsP = api
      .skills()
      .then((ss) =>
        ss.map((s): ExtItem => ({
          id: `skill:${s.name}`,
          type: "skill",
          name: s.name,
          version: blankVersion(),
          source: "local",
          enabled: true,
          description: s.description,
        })),
      )
      .catch(() => [] as ExtItem[]);
    const toolsP = api
      .tools()
      .then((ts) =>
        ts
          .filter((t) => t.kind !== "builtin")
          .map((t): ExtItem => ({
            id: `tool:${t.key}`,
            type: "custom-tool",
            name: t.key,
            version: blankVersion(),
            source: t.exec ? "upload" : "template",
            enabled: t.enabled,
            description: t.description,
          })),
      )
      .catch(() => [] as ExtItem[]);
    const mcpP = api
      .mcpServers()
      .then((ms) =>
        ms.map((m): ExtItem => ({
          id: `mcp:${m.id}`,
          type: "mcp",
          name: m.name,
          version: blankVersion(),
          source: m.url ? "upload" : "local",
          enabled: m.enabled,
          description: m.transport,
        })),
      )
      .catch(() => [] as ExtItem[]);
    const agentsP = api
      .agents()
      .then((as) =>
        as.filter((a) => !a.builtin).map((a): ExtItem => ({
          id: `agent:${a.key}`,
          type: "agent",
          name: a.name,
          version: blankVersion(),
          source: "template",
          enabled: a.enabled,
          description: a.description,
        })),
      )
      .catch(() => [] as ExtItem[]);

    Promise.all([skillsP, toolsP, mcpP, agentsP])
      .then(([skills, tools, mcps, agents]) =>
        setItems([...skills, ...tools, ...mcps, ...agents]),
      )
      .finally(() => setLoading(false));
  }, []);

  React.useEffect(() => {
    load();
  }, [load]);

  // ── Toggle enabled ─────────────────────────────────────────────────────
  const toggleEnabled = (item: ExtItem, next: boolean) => {
    setItems((cur) =>
      cur.map((i) => (i.id === item.id ? { ...i, enabled: next } : i)),
    );
    const run = async () => {
      try {
        if (item.type === "skill") {
          await api.updateSkillMeta(item.name, { description: item.description });
        } else if (item.type === "custom-tool") {
          const t = (await api.tools()).find((x) => x.key === item.name);
          if (t) await api.saveTool(t.key, { ...t, enabled: next });
        } else if (item.type === "mcp") {
          const id = Number(item.id.split(":")[1]);
          const m = (await api.mcpServers()).find((x) => x.id === id);
          if (m) await api.saveMcpServer({ ...m, enabled: next });
        } else if (item.type === "agent") {
          const key = item.id.slice("agent:".length);
          await api.updateAgent(key, item.name, item.description ?? "", next);
        }
        toast.success(`${item.name} ${next ? "enabled" : "disabled"}`);
      } catch (e) {
        toggleEnabled(item, !next); // revert
        toast.error("Toggle failed: " + (e as Error).message);
      } finally {
        load();
      }
    };
    void run();
  };

  // ── Uninstall ──────────────────────────────────────────────────────────
  const uninstall = async (item: ExtItem) => {
    if (!window.confirm(`Uninstall "${item.name}"? This cannot be undone.`)) return;
    try {
      if (item.type === "skill") await api.deleteSkill(item.name);
      else if (item.type === "custom-tool") await api.deleteCustomTool(item.name);
      else if (item.type === "mcp") await api.deleteMcpServer(Number(item.id.split(":")[1]));
      else if (item.type === "agent") {
        await api.deleteAgent(item.id.slice("agent:".length));
      }
      toast.success(`Uninstalled ${item.name}`);
      load();
    } catch (e) {
      toast.error("Uninstall failed: " + (e as Error).message);
    }
  };

  // ── Install paths ──────────────────────────────────────────────────────
  const install = async () => {
    try {
      if (installPath === "upload") {
        if (!uploadFile) { toast.error("Choose a file to upload"); return; }
        setUploading(true);
        if (installType === "skill") {
          await api.uploadSkill(uploadFile);
        } else {
          const parsed = JSON.parse(await uploadFile.text());
          if (installType === "custom-tool") {
            if (!parsed.key || !parsed.description) throw new Error("custom tool needs key + description");
            await api.createCustomTool({
              key: parsed.key,
              description: parsed.description,
              schema: parsed.schema ?? { type: "object", properties: {} },
              agents: parsed.agents ?? [],
              enabled: parsed.enabled ?? true,
              kind: parsed.kind ?? "command",
              exec: parsed.exec ?? {},
              deferred: parsed.deferred ?? false,
            });
          } else if (installType === "mcp") {
            await api.saveMcpServer({
              name: parsed.name,
              transport: parsed.transport ?? "stdio",
              command: parsed.command,
              args: parsed.args ?? [],
              env: parsed.env ?? {},
              url: parsed.url,
              enabled: parsed.enabled ?? true,
            });
          } else {
            if (!parsed.key || !parsed.name) throw new Error("agent needs key + name");
            await api.createAgent(parsed.key, parsed.name, parsed.description ?? "");
          }
        }
        toast.success(`Installed ${uploadFile.name}`);
      } else if (installPath === "paste") {
        setPasting(true);
        const parsed = JSON.parse(pasteConfig || "{}");
        if (pasteKind === "custom-tool") {
          if (!parsed.key || !parsed.description) throw new Error("custom tool needs key + description");
          await api.createCustomTool({
            key: parsed.key,
            description: parsed.description,
            schema: parsed.schema ?? { type: "object", properties: {} },
            agents: parsed.agents ?? [],
            enabled: parsed.enabled ?? true,
            kind: parsed.kind ?? "command",
            exec: parsed.exec ?? {},
            deferred: parsed.deferred ?? false,
          });
        } else if (pasteKind === "mcp") {
          await api.saveMcpServer({
            name: parsed.name,
            transport: parsed.transport ?? "stdio",
            command: parsed.command,
            args: parsed.args ?? [],
            env: parsed.env ?? {},
            url: parsed.url,
            enabled: parsed.enabled ?? true,
          });
        } else {
          if (!parsed.key || !parsed.name) throw new Error("agent needs key + name");
          await api.createAgent(parsed.key, parsed.name, parsed.description ?? "");
        }
        toast.success(`Installed via paste`);
      } else {
        setTemplating(true);
        if (templateKind === "skill") {
          if (!templateName.trim()) throw new Error("name is required");
          await api.createSkill({
            name: templateName.trim(),
            description: templateDesc.trim() || `Use this skill when performing the ${templateName.trim()} workflow.`,
            version: "1.0.0",
            tags: [templateName.trim()],
          });
        } else if (templateKind === "custom-tool") {
          if (!templateName.trim()) throw new Error("name is required");
          await api.createCustomTool({
            key: templateName.trim(),
            description: templateDesc.trim() || "Custom tool from template",
            schema: { type: "object", properties: {} },
            agents: [],
            enabled: true,
            kind: "command",
            exec: {},
            deferred: false,
          });
        } else if (templateKind === "mcp") {
          if (!templateName.trim()) throw new Error("name is required");
          await api.saveMcpServer({
            name: templateName.trim(),
            transport: "stdio",
            command: "",
            args: [],
            env: {},
            enabled: true,
          });
        } else {
          if (!templateName.trim()) throw new Error("name is required");
          const key = templateName
            .trim()
            .toLowerCase()
            .replace(/[^a-z0-9]+/g, "_")
            .replace(/^_+|_+$/g, "");
          if (!key) throw new Error("agent name must include a letter or digit");
          await api.createAgent(
            key,
            templateName.trim(),
            templateDesc.trim() || "Custom agent created from template",
          );
        }
        toast.success(`Installed from template`);
      }
      setInstallOpen(false);
      load();
    } catch (e) {
      toast.error("Install failed: " + (e as Error).message);
    } finally {
      setUploading(false);
      setPasting(false);
      setTemplating(false);
    }
  };

  const onUploadPick = (e: React.ChangeEvent<HTMLInputElement>) => {
    const f = e.target.files?.[0] ?? null;
    setUploadFile(f);
    e.target.value = "";
  };

  const canInstall = () => {
    if (installPath === "upload") return !!uploadFile;
    if (installPath === "paste") {
      try { JSON.parse(pasteConfig || "{}"); return !!pasteConfig.trim(); } catch { return false; }
    }
    return !!templateName.trim();
  };

  const itemRows = React.useMemo(() => {
    return [...items].sort((a, b) => a.name.localeCompare(b.name));
  }, [items]);

  return (
    <div className="flex flex-1 flex-col overflow-hidden">
      <div className="flex items-center gap-3 border-b px-4 py-2.5 lg:px-6 flex-shrink-0">
        <div className="flex flex-col gap-0.5">
          <h1 className="text-sm font-semibold leading-tight">Extensibility</h1>
          <p className="text-muted-foreground text-xs">
            Install commands, skills, plugins, extensions, MCPs and agents. Upload an archive, paste a config, or create from a template.
          </p>
        </div>
        <Button
          size="sm"
          onClick={() => { setInstallOpen(true); setInstallPath("upload"); }}
          className="ml-auto"
        >
          <PlusIcon className="size-3.5" /> Install
        </Button>
      </div>

      <div className="flex-1 overflow-auto p-4">
        {loading ? (
          <div className="flex h-full items-center justify-center">
            <p className="text-muted-foreground text-xs">Loading extensions…</p>
          </div>
        ) : itemRows.length === 0 ? (
          <div className="flex h-full flex-col items-center justify-center text-muted-foreground text-sm">
            <p>No extensions installed yet.</p>
            <Button size="sm" onClick={() => { setInstallOpen(true); setInstallPath("template"); }} className="mt-3">
              Install your first extension
            </Button>
          </div>
        ) : (
          <div className="rounded-lg border">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableCell className="w-20">Type</TableCell>
                  <TableCell>Name</TableCell>
                  <TableCell className="w-24">Version</TableCell>
                  <TableCell className="w-28">Source</TableCell>
                  <TableCell className="w-20">Enabled</TableCell>
                  <TableCell className="w-32">Actions</TableCell>
                </TableRow>
              </TableHeader>
              <TableBody>
                {itemRows.map((item) => (
                  <TableRow key={item.id}>
                    <TableCell className="font-mono text-xs">
                      <span className="flex items-center gap-1">
                        {React.createElement(TYPE_ICON[item.type], {
                          className: "size-3.5 text-muted-foreground",
                        })}
                        {TYPE_LABEL[item.type]}
                      </span>
                    </TableCell>
                    <TableCell className="font-medium">{item.name}</TableCell>
                    <TableCell className="text-muted-foreground text-xs">{item.version}</TableCell>
                    <TableCell className="text-muted-foreground text-xs">{item.source}</TableCell>
                    <TableCell>
                      <Switch
                        checked={item.enabled}
                        onCheckedChange={(v) => toggleEnabled(item, v)}
                        aria-describedby={`ext-toggle-${item.id}`}
                      />
                    </TableCell>
                    <TableCell>
                      <Button
                        size="sm"
                        variant="destructive"
                        onClick={() => uninstall(item)}
                        className="w-full"
                      >
                        <Trash2Icon className="size-3.5 mr-1.5" /> Uninstall
                      </Button>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </div>
        )}
      </div>

      {/* ── Install sheet ── */}
      <Sheet open={installOpen} onOpenChange={(o) => { setInstallOpen(o); if (!o) { setUploadFile(null); setPasteConfig(""); setTemplateName(""); setTemplateDesc(""); } }}>
        <SheetContent side="right" className="flex w-full flex-col gap-0 data-[side=right]:sm:max-w-xl">
          <SheetHeader className="px-4 pt-4">
            <SheetTitle>Install extension</SheetTitle>
            <SheetDescription>
              Choose an extension type and an intake path: upload an archive, paste a config, or create from a template.
            </SheetDescription>
          </SheetHeader>
          <div className="flex min-h-0 flex-1 flex-col overflow-y-auto px-4 pb-4 pt-4 data-[state=inactive]:hidden">
            <div className="grid gap-1.5 mb-3">
              <Label htmlFor="ext-type">Extension type <span className="text-destructive">*</span></Label>
              <Select
                value={installType}
                onValueChange={(v) => setInstallType(v as ExtType)}
              >
                <SelectTrigger className="w-48">
                  <SelectValue placeholder="Choose a type" />
                </SelectTrigger>
                <SelectContent>
                  {[ "skill", "custom-tool", "mcp", "agent" ].map((t) => (
                    <SelectItem key={t} value={t}>
                      {TYPE_LABEL[t as ExtType]}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            <div className="grid gap-1.5 mb-3">
              <Label htmlFor="ext-path">Intake path <span className="text-destructive">*</span></Label>
              <Select
                value={installPath}
                onValueChange={(v) => setInstallPath(v as "upload" | "paste" | "template")}
              >
                <SelectTrigger className="w-48">
                  <SelectValue placeholder="Choose an intake path" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="upload">Upload archive / file</SelectItem>
                  <SelectItem value="paste">Paste configuration (JSON)</SelectItem>
                  <SelectItem value="template">Create from template</SelectItem>
                </SelectContent>
              </Select>
            </div>

            {/* Upload path */}
            {installPath === "upload" && (
              <div className="space-y-3">
                <Label htmlFor="ext-upload">File <span className="text-destructive">*</span></Label>
                <input
                  id="ext-upload"
                  type="file"
                  className="hidden"
                  onChange={onUploadPick}
                />
                <Button
                  size="sm"
                  variant="outline"
                  className="w-full"
                  onClick={() => {
                    const el = document.getElementById("ext-upload") as HTMLInputElement | null;
                    el?.click();
                  }}
                >
                  {uploadFile ? <UploadIcon className="size-3.5 mr-1.5" /> : <PlusIcon className="size-3.5 mr-1.5" />}
                  {uploadFile ? uploadFile.name : "Choose file"}
                </Button>
                {uploadFile && (
                  <p className="text-muted-foreground text-xs">
                    {installType === "skill"
                      ? "A .zip archive containing SKILL.md"
                      : "A JSON configuration file for the selected extension type"}
                  </p>
                )}
              </div>
            )}

            {/* Paste path */}
            {installPath === "paste" && (
              <div className="space-y-3">
                <Label htmlFor="ext-paste-kind">Paste as <span className="text-destructive">*</span></Label>
                <Select
                  value={pasteKind}
                  onValueChange={(v) => setPasteKind(v as "custom-tool" | "mcp" | "agent")}
                >
                  <SelectTrigger className="w-48">
                    <SelectValue placeholder="Choose kind" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="custom-tool">Custom tool (JSON)</SelectItem>
                    <SelectItem value="mcp">MCP server (JSON)</SelectItem>
                    <SelectItem value="agent">Agent (JSON)</SelectItem>
                  </SelectContent>
                </Select>
                <Label htmlFor="ext-paste">Configuration JSON <span className="text-destructive">*</span></Label>
                <Textarea
                  id="ext-paste"
                  className="font-mono text-xs resize-none min-h-[160px]"
                  placeholder='{\n  "name": "example",\n  "description": "..."\n}'
                  value={pasteConfig}
                  onChange={(e) => setPasteConfig(e.target.value)}
                />
                <p className="text-muted-foreground text-xs">
                  Valid JSON required. Invalid input is rejected with a reason.
                </p>
              </div>
            )}

            {/* Template path */}
            {installPath === "template" && (
              <div className="space-y-3">
                <Label htmlFor="ext-template-kind">Create <span className="text-destructive">*</span></Label>
                <Select
                  value={templateKind}
                  onValueChange={(v) => setTemplateKind(v as "skill" | "custom-tool" | "mcp" | "agent")}
                >
                  <SelectTrigger className="w-48">
                    <SelectValue placeholder="Choose kind" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="skill">Skill</SelectItem>
                    <SelectItem value="custom-tool">Custom tool</SelectItem>
                    <SelectItem value="mcp">MCP server</SelectItem>
                    <SelectItem value="agent">Agent</SelectItem>
                  </SelectContent>
                </Select>
                <div className="grid gap-1.5">
                  <Label htmlFor="ext-template-name">Name <span className="text-destructive">*</span></Label>
                  <Input id="ext-template-name" placeholder="my-skill" value={templateName} onChange={(e) => setTemplateName(e.target.value)} />
                </div>
                <div className="grid gap-1.5">
                  <Label htmlFor="ext-template-desc">Description</Label>
                  <Input id="ext-template-desc" placeholder="What this extension does" value={templateDesc} onChange={(e) => setTemplateDesc(e.target.value)} />
                </div>
              </div>
            )}
          </div>

          <SheetFooter className="flex-row justify-end gap-2 border-t px-4 py-3">
            <Button variant="outline" onClick={() => setInstallOpen(false)}>
              Cancel
            </Button>
            <Button
              onClick={install}
              disabled={!canInstall() || uploading || pasting || templating}
            >
              {uploading || pasting || templating ? "Installing…" : "Install"}
            </Button>
          </SheetFooter>
        </SheetContent>
      </Sheet>
    </div>
  );
}
