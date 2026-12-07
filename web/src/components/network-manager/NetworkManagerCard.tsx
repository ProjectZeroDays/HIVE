"use client";

import * as React from "react";
import { 
  Wifi, Shield, Cloud, Zap, Activity, AlertCircle, CheckCircle, Loader2, 
  Info, Settings, Layout, Monitor, Network 
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { api } from "@/lib/api";

type TunnelType = "tailscale" | "cloudflare" | "opentunnel" | "ngrok" | "none";

interface NetworkConfig {
  enabled: boolean;
  primary: TunnelType;
  secondary: TunnelType | null;
  tailscale: { authKey: string; enabled: boolean };
  cloudflare: { tunnelToken: string; enabled: boolean };
  opentunnel: { endpoint: string; authKey: string; enabled: boolean };
  ngrok: { authtoken: string; enabled: boolean };
  stealthMode: boolean;
  autoConfigured: boolean;
  tunnels: Record<string, {
    enabled: boolean;
    status: "connected" | "disconnected" | "error";
    url?: string;
    latency?: number;
  }>;
}

const TUNNEL_OPTIONS: { value: TunnelType; label: string; description: string }[] = [
  { value: "tailscale", label: "Tailscale", description: "Mesh VPN for private network access" },
  { value: "cloudflare", label: "Cloudflare Tunnel", description: "Secure tunnel without public IP" },
  { value: "opentunnel", label: "OpenTunnel.xyz", description": "Reverse tunnel for bypassing firewalls" },
  { value: "ngrok", label: "ngrok", description: "Quick public exposure via tunnel" },
];

export function NetworkManagerCard() {
  const [config, setConfig] = React.useState<NetworkConfig>({
    enabled: false,
    primary: "tailscale",
    secondary: null,
    tailscale: { authKey: "", enabled: false },
    cloudflare: { tunnelToken: "", enabled: false },
    opentunnel: { endpoint: "", authKey: "", enabled: false },
    ngrok: { authtoken: "", enabled: false },
    stealthMode: true,
    autoConfigured: false,
    tunnels: {},
  });
  const [loading, setLoading] = React.useState(false);
  const [warnings, setWarnings] = React.useState<string[]>([]);
  const [autoConfigResult, setAutoConfigResult] = React.useState<{ os: string; arch: string; ram: number; recommended: { primary: TunnelType; secondary: TunnelType | null } } | null>(null);

  const handleTunnelChange = (type: "primary" | "secondary", value: TunnelType) => {
    setConfig(prev => {
      const newConfig = { ...prev, [type]: value };
      
      // Check incompatibilities
      const conflicts: string[] = [];
      
      // Tailscale vs Cloudflare Tunnel - both use port 443 and similar routing
      if ((newConfig.primary === "tailscale" && newConfig.secondary === "cloudflare") ||
          (newConfig.primary === "cloudflare" && newConfig.secondary === "tailscale")) {
        conflicts.push("Tailscale and Cloudflare Tunnel both use port 443 and cannot run simultaneously. Choose one.");
      }
      
      // OpenTunnel.xyz vs ngrok - both are HTTP tunnel services
      if ((newConfig.primary === "opentunnel" && newConfig.secondary === "ngrok") ||
          (newConfig.primary === "ngrok" && newConfig.secondary === "opentunnel")) {
        conflicts.push("OpenTunnel.xyz and ngrok both provide HTTP tunneling on the same ports. Choose one.");
      }

      if (conflicts.length > 0) {
        // Revert the change - keep previous value
        const revertTo = type === "primary" ? prev.secondary : prev.primary;
        setConfig(prev => ({ ...prev, [type]: revertTo }));
        setWarnings(conflicts);
        return prev;
      }

      setWarnings([]);
      return newConfig;
    });
  };

  const handleAutoConfigure = async () => {
    setLoading(true);
    try {
      const resp = await api.post("/api/network/auto-configure", {});
      setConfig(prev => ({
        ...prev,
        ...resp.data.config,
        autoConfigured: true,
      }));
      setAutoConfigResult(resp.data.detection);
      setWarnings([]);
    } catch (err) {
      console.error("Auto-configure failed", err);
    } finally {
      setLoading(false);
    }
  };

  const handleToggleTunnel = (type: "tailscale" | "cloudflare" | "opentunnel" | "ngrok") => {
    setConfig(prev => {
      const newConfig = { ...prev };
      const target = newConfig[type as keyof typeof newConfig] as any;
      target.enabled = !target.enabled;
      return newConfig;
    });
  };

  const handleSave = async () => {
    setLoading(true);
    try {
      await api.post("/api/network/config", config);
      toast.success("Network configuration saved");
    } catch (err) {
      toast.error("Failed to save network config");
    } finally {
      setLoading(false);
    }
  };

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <Network className="h-5 w-5" /> Network Manager & Tunneling
        </CardTitle>
        <CardDescription>
          Configure global proxy/tunnel settings with automatic conflict detection
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-6">
        
        {/* Auto-configure section */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Layout className="h-4 w-4" /> Auto-Configuration
            </CardTitle>
            <CardDescription>
              Auto-detect system resources and recommend optimal network configuration
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-3">
            <Button
              onClick={handleAutoConfigure}
              disabled={loading}
              className="w-full"
            >
              {loading ? <RefreshCw className="h-4 w-4 animate-spin" /> : <RefreshCw className="h-4 w-4" />}
              {loading ? "Detecting System..." : "Auto-Configure Network"}
            </Button>
            
            {autoConfigResult && (
              <div className="bg-muted/50 p-3 rounded-lg">
                <h3 className="text-sm font-medium">Recommended Configuration</h3>
                <p className="text-xs text-muted-foreground">
                  OS: {autoConfigResult.os} | Arch: {autoConfigResult.arch} | RAM: {autoConfigResult.ramGB} GB
                </p>
                <div className="flex items-center gap-2 text-sm">
                  <span className="font-medium">Primary: </span>
                  <span className="font-bold">{autoConfigResult.recommended.primary}</span>
                </div>
                <div className="flex items-center gap-2 text-sm">
                  <span className="font-medium">Secondary: </span>
                  <span className="font-bold">{autoConfigResult.recommended.secondary ?? "None"}</span>
                </div>
              </div>
            )}
          </CardContent>
        </Card>

        {/* Warnings Panel */}
        {warnings.length > 0 && (
          <Alert variant="destructive">
            <AlertTitle>Configuration Conflicts</AlertTitle>
            <AlertDescription>
              {warnings.map((w, i) => (
                <div key={i} className="text-xs mb-1">{w}</div>
              ))}
            </AlertDescription>
          </Alert>
        )}

        {/* Primary Tunnel Selector */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Network className="h-4 w-4" /> Primary Tunnel Provider
            </CardTitle>
            <CardDescription>
              Primary tunnel for all OpenFable traffic. Conflicts are automatically detected.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <Select
              value={config.primary}
              onValueChange={(val) => handleTunnelChange("primary", val as TunnelType)}
            >
              <SelectTrigger>
                <SelectValue placeholder="Select primary tunnel" />
              </SelectTrigger>
              <SelectContent>
                {TUNNEL_OPTIONS.map((t) => (
                  <SelectItem key={t.value} value={t.value}>
                    {t.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <p className="text-xs text-muted-foreground">
              Primary tunnel handles all OpenFable traffic with the selected protocol.
            </p>
          </CardContent>
        </Card>

        {/* Secondary Tunnel Selector */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Shield className="h-4 w-4" /> Secondary Tunnel (Fallback)
            </CardTitle>
            <CardDescription>
              Optional secondary tunnel for redundancy. Cannot conflict with primary.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <Select
              value={config.secondary}
              onValueChange={(val) => handleTunnelChange("secondary", val as TunnelType)}
            >
              <SelectTrigger>
                <SelectValue placeholder="Select secondary tunnel" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="none">None</SelectItem>
                {TUNNEL_OPTIONS.map((t) => (
                  <SelectItem key={t.value} value={t.value}>
                    {t.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <p className="text-xs text-muted-foreground">
              Provides redundancy if primary tunnel fails. Cannot conflict with primary selection.
            </p>
          </CardContent>
        </Card>

        {/* Provider-Specific Configuration */}
        <Tabs defaultValue="tailscale" className="w-full">
          <TabsList className="[&_[role=tab]]:border-b-[2px]">
            <TabsTrigger value="tailscale">Tailscale</TabsTrigger>
            <TabsTrigger value="cloudflare">Cloudflare Tunnel</TabsTrigger>
            <TabsTrigger value="opentunnel">OpenTunnel.xyz</TabsTrigger>
            <TabsTrigger value="ngrok">ngrok</TabsTrigger>
          </TabsList>

          {/* Tailscale Config */}
          <TabsContent value="tailscale">
            <Card className="p-4">
              <CardHeader>
                <CardTitle>Tailscale Configuration</CardTitle>
              </CardHeader>
              <CardContent className="space-y-3">
                <div className="flex items-center justify-between">
                  <Label htmlFor="tailscale-enabled">Enable Tailscale</Label>
                  <Switch checked={config.tailscale.enabled} onCheckedChange={(v) => setConfig(prev => ({ ...prev, tailscale: { ...prev.tailscale, enabled: v } }))} />
                </div>
                <div className="flex flex-col gap-2">
                  <Label htmlFor="tailscale-authkey">Auth Key</Label>
                  <Input
                    id="tailscale-authkey"
                    type="password"
                    placeholder="tskey-auth-k..."
                    value={config.tailscale.authKey}
                    onChange={(e) => setConfig(prev => ({ ...prev, tailscale: { ...prev.tailscale, authKey: e.target.value } }))}
                  />
                </div>
                <p className="text-xs text-muted-foreground">
                  Get your auth key from https://login.tailscale.com/admin/settings/keys
                </p>
              </div>
            </CardContent>
          </Card>
          </TabsContent>

          {/* Cloudflare Tunnel Config */}
          <TabsContent value="cloudflare">
            <Card className="p-4">
              <CardHeader>
                <CardTitle>Cloudflare Tunnel Configuration</CardTitle>
              </CardHeader>
              <CardContent className="space-y-3">
                <div className="flex items-center justify-between">
                  <Label htmlFor="cloudflare-enabled">Enable Cloudflare Tunnel</Label>
                  <Switch checked={config.cloudflare.enabled} onCheckedChange={(v) => setConfig(prev => ({ ...prev, cloudflare: { ...prev.cloudflare, enabled: v } }))} />
                </div>
                <div className="flex flex-col gap-2">
                  <Label htmlFor="cloudflare-token">Tunnel Token</Label>
                  <Input
                    id="cloudflare-token"
                    type="password"
                    placeholder="eyJhIjoi..."
                    value={config.cloudflare.tunnelToken}
                    onChange={(e) => setConfig(prev => ({ ...prev, cloudflare: { ...prev.cloudflare, tunnelToken: e.target.value } }))}
                  />
                </div>
                <p className="text-xs text-muted-foreground">
                  Get your tunnel token from https://one.dash.cloudflare.com/
                </p>
              </div>
            </CardContent>
          </Card>
          </TabsContent>

          {/* OpenTunnel Config */}
          <TabsContent value="opentunnel">
            <Card className="p-4">
              <CardHeader>
                <CardTitle>OpenTunnel.xyz Configuration</CardTitle>
              </CardHeader>
              <CardContent className="space-y-3">
                <div className="flex items-center justify-between">
                  <Label htmlFor="opentunnel-enabled">Enable OpenTunnel</Label>
                  <Switch checked={config.opentunnel.enabled} onCheckedChange={(v) => setConfig(prev => ({ ...prev, opentunnel: { ...prev.opentunnel, enabled: v } }))} />
                </div>
                <div className="flex flex-col gap-2">
                  <Label htmlFor="opentunnel-endpoint">Endpoint URL</Label>
                  <Input id="opentunnel-endpoint" placeholder="https://api.opentunnel.xyz" value={config.opentunnel.endpoint} onChange={(e) => setConfig(prev => ({ ...prev, opentunnel: { ...prev.opentunnel, endpoint: e.target.value } }))} />
                  <Label htmlFor="opentunnel-authkey">Auth Key</Label>
                  <Input id="opentunnel-authkey" type="password" placeholder="ot_tunnel_..." value={config.opentunnel.authKey} onChange={(e) => setConfig(prev => ({ ...prev, opentunnel: { ...prev.opentunnel, authKey: e.target.value } }))} />
                </div>
              </div>
            </CardContent>
          </Card>
          </TabsContent>

          {/* Ngrok Config */}
          <TabsContent value="ngrok">
            <Card className="p-4">
              <CardHeader>
                <CardTitle>ngrok Configuration</CardTitle>
              </CardHeader>
              <CardContent className="space-y-3">
                <div className="flex items-center justify-between">
                  <Label htmlFor="ngrok-enabled">Enable ngrok</Label>
                  <Switch checked={config.ngrok.enabled} onCheckedChange={(v) => setConfig(prev => ({ ...prev, ngrok: { ...prev.ngrok, enabled: v } }))} />
                </div>
                <div className="flex flex-col gap-2">
                  <Label htmlFor="ngrok-authtoken">Auth Token</Label>
                  <Input id="ngrok-authtoken" type="password" placeholder="2XXXXXXXX" value={config.ngrok.authtoken} onChange={(e) => setConfig(prev => ({ ...prev, ngrok: { ...prev.ngrok, authtoken: e.target.value } }))} />
                </div>
                <p className="text-xs text-muted-foreground">
                  Get your authtoken from https://dashboard.ngrok.com/get-started/setup
                </p>
              </div>
            </CardContent>
          </Card>
          </TabsContent>
        </Tabs>

        {/* Stealth Mode */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Shield className="h-4 w-4" /> Stealth Mode
            </CardTitle>
            <CardDescription>
              Route all OpenFable traffic through the configured tunnel(s) to hide source IP
            </CardDescription>
          </CardHeader>
          <CardContent>
            <div className="flex items-center justify-between">
              <Label>Enable Stealth Mode</Label>
              <Switch
                checked={config.stealthMode}
                onCheckedChange={(v) => setConfig(prev => ({ ...prev, stealthMode: v }))}
              />
            </div>
            <p className="text-xs text-muted-foreground">
              When enabled, all OpenFable outbound traffic is routed through the selected tunnel(s).
            </p>
          </CardContent>
        </Card>

        <div className="flex justify-end">
          <Button onClick={handleSave} disabled={loading} className="w-full">
            {loading ? "Saving..." : "Save Network Configuration"}
          </Button>
        </div>
      </CardContent>
      </Card>
    </div>
  );
}
