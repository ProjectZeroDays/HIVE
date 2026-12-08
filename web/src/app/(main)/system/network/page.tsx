"use client";

import * as React from "react";

import {
  AlertTriangleIcon,
  CopyIcon,
  ExternalLinkIcon,
  NetworkIcon,
  ShieldCheckIcon,
  SparklesIcon,
} from "lucide-react";
import { toast } from "sonner";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { api, NetworkConflictError } from "@/lib/api";
import type { Settings } from "@/lib/types";

type NetworkStatus = {
  tor: { enabled: boolean; installed: boolean; running: boolean; socks_address: string };
  dnscrypt: { enabled: boolean; installed: boolean; running: boolean; listen_address: string };
  cloudflare: { enabled: boolean; installed: boolean; running: boolean; auth_url: string };
  tailscale: { enabled: boolean; installed: boolean; running: boolean; backend_state: string; auth_url: string };
  dnscrypt_resolver?: {
    name: string;
    server_name: string;
    transport: string;
    reverse_dns: boolean;
    no_logging: boolean;
    dnssec: boolean;
    onion_support: boolean;
    relay_support: boolean;
  };
};

type NetworkConflict = {
  code: string;
  fields: string[];
  title: string;
  reason: string;
};

const safeHttpUrl = (value?: string): string | undefined => {
  if (!value) return undefined;
  const trimmed = value.trim();
  return /^https?:\/\//i.test(trimmed) ? trimmed : undefined;
};

export default function NetworkSettingsPage() {
  const [loaded, setLoaded] = React.useState(false);
  const [saving, setSaving] = React.useState(false);
  const [settings, setSettings] = React.useState<Settings | null>(null);
  const [status, setStatus] = React.useState<NetworkStatus | null>(null);
  const [authUrl, setAuthUrl] = React.useState("");
  const [loggingIn, setLoggingIn] = React.useState(false);
  const [conflicts, setConflicts] = React.useState<NetworkConflict[]>([]);

  const refresh = React.useCallback(async () => {
    const [nextSettings, nextStatus] = await Promise.all([api.settings(), api.networkStatus().catch(() => null)]);
    setSettings(nextSettings);
    if (nextStatus) setStatus(nextStatus);
  }, []);

  React.useEffect(() => {
    void refresh().finally(() => setLoaded(true));
  }, [refresh]);

  // A quick tunnel URL appears only after cloudflared prints it, so poll while
  // the tunnel is enabled but no URL is known yet instead of showing a stale one.
  const tunnelUrl = settings?.cloudflare_tunnel_url || status?.cloudflare.auth_url || "";
  React.useEffect(() => {
    if (!settings?.cloudflare_tunnel_enabled || tunnelUrl) return;
    const id = window.setInterval(() => {
      void refresh();
    }, 2000);
    return () => window.clearInterval(id);
  }, [settings?.cloudflare_tunnel_enabled, tunnelUrl, refresh]);

  const save = async (patch: Partial<Settings>, success: string) => {
    setSaving(true);
    try {
      const next = await api.setSettings(patch);
      setSettings(next);
      await refresh();
      toast.success(success);
    } catch (error) {
      if (error instanceof NetworkConflictError) {
        setConflicts(error.conflicts);
        return;
      }
      toast.error(error instanceof Error ? error.message : "Network settings could not be saved");
    } finally {
      setSaving(false);
    }
  };

  const incompatibility = React.useMemo(() => {
    if (!settings) return "";
    if (settings.tor_enabled && settings.tailscale_enabled) {
      return "Tor and Tailscale cannot both be route-level egress providers; keep only one enabled.";
    }
    if (settings.tor_enabled && settings.global_proxy) {
      return "Tor is blocked while a global proxy is configured because the two route providers conflict.";
    }
    if ((settings.tor_enabled || settings.tor_onion_enabled) && settings.dnscrypt_enabled) {
      return "DNSCrypt and Tor/Onion resolution cannot run together because clearnet DNS may bypass the Tor route.";
    }
    if ((settings.tor_enabled || settings.tor_onion_enabled) && settings.cloudflare_tunnel_enabled) {
      return "Cloudflare Tunnel cannot be combined with Tor/Onion isolation.";
    }
    return "";
  }, [settings]);

  const setTor = (enabled: boolean) => {
    void save({ tor_enabled: enabled }, enabled ? "Tor enabled" : "Tor disabled");
  };

  const setDnsCrypt = (enabled: boolean) => {
    void save({ dnscrypt_enabled: enabled }, enabled ? "DNSCrypt enabled" : "DNSCrypt disabled");
  };

  const setTorOnion = (enabled: boolean) => {
    void save(
      { tor_onion_enabled: enabled, tor_enabled: enabled ? true : undefined },
      enabled ? "Tor/onion routing enabled" : "Tor/onion routing disabled",
    );
  };

  const setCloudflareTunnel = (enabled: boolean) => {
    void save(
      { cloudflare_tunnel_enabled: enabled },
      enabled ? "Cloudflare Tunnel enabled" : "Cloudflare Tunnel disabled",
    );
  };

  const setTailscale = (enabled: boolean) => {
    if (enabled && incompatibility) return;
    void save({ tailscale_enabled: enabled }, enabled ? "Tailscale enabled" : "Tailscale disabled");
  };

  const startTailscaleLogin = async () => {
    setLoggingIn(true);
    try {
      const result = await api.tailscaleLogin();
      setAuthUrl(result.auth_url);
      await refresh();
      toast.success(result.message);
    } catch (error) {
      toast.error(error instanceof Error ? error.message : "Tailscale login could not be started");
    } finally {
      setLoggingIn(false);
    }
  };

  const torStatus = status?.tor;
  const dnsStatus = status?.dnscrypt;
  const tailscaleStatus = status?.tailscale;

  return (
    <div className="flex flex-1 flex-col gap-4 md:gap-6">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <p className="text-[10px] font-semibold uppercase tracking-[0.24em] text-primary">Network control</p>
          <h1 className="text-xl font-semibold tracking-tight">Network security</h1>
          <p className="text-sm text-muted-foreground">Route, DNS, and private overlay configuration</p>
        </div>
        <Badge variant={incompatibility ? "destructive" : "secondary"} className="gap-1.5">
          <ShieldCheckIcon className="size-3" />
          {incompatibility ? "Conflict detected" : "Configuration valid"}
        </Badge>
      </div>

      {incompatibility && (
        <Card className="border-destructive/40 bg-destructive/5">
          <CardContent className="pt-4 text-sm text-destructive">{incompatibility}</CardContent>
        </Card>
      )}

      <div className="grid gap-4 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <NetworkIcon className="size-4 text-primary" /> Tor
            </CardTitle>
            <CardDescription>Route target traffic through the local Tor SOCKS listener.</CardDescription>
          </CardHeader>
          <CardContent className="flex flex-col gap-4">
            <div className="flex items-center justify-between">
              <Label htmlFor="tor-enabled">Tor routing</Label>
              <Switch
                id="tor-enabled"
                checked={!!settings?.tor_enabled}
                disabled={!loaded || saving}
                onCheckedChange={setTor}
              />
            </div>
            <div className="flex items-center justify-between">
              <Label htmlFor="tor-onion">.onion routing posture</Label>
              <Switch
                id="tor-onion"
                checked={!!settings?.tor_onion_enabled}
                disabled={!loaded || saving}
                onCheckedChange={setTorOnion}
              />
            </div>
            <div className="flex flex-col gap-2">
              <Label htmlFor="tor-address">SOCKS address</Label>
              <Input
                id="tor-address"
                value={settings?.tor_socks_address ?? "127.0.0.1:9050"}
                disabled={!loaded || saving}
                onChange={(event) =>
                  setSettings((current) => (current ? { ...current, tor_socks_address: event.target.value } : current))
                }
                onBlur={(event) =>
                  void save({ tor_socks_address: event.target.value.trim() }, "Tor SOCKS address saved")
                }
              />
            </div>
            <p className="text-xs text-muted-foreground">
              {torStatus?.installed ? "Installed" : "Not installed"} · {torStatus?.running ? "Running" : "Stopped"}
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <ShieldCheckIcon className="size-4 text-primary" /> DNSCrypt
            </CardTitle>
            <CardDescription>Use encrypted, authenticated DNS resolvers locally.</CardDescription>
          </CardHeader>
          <CardContent className="flex flex-col gap-4">
            <div className="flex items-center justify-between">
              <Label htmlFor="dnscrypt-enabled">DNSCrypt routing</Label>
              <Switch
                id="dnscrypt-enabled"
                checked={!!settings?.dnscrypt_enabled}
                disabled={!loaded || saving}
                onCheckedChange={setDnsCrypt}
              />
            </div>
            <div className="flex flex-col gap-2">
              <Label htmlFor="dnscrypt-address">Local resolver</Label>
              <Input
                id="dnscrypt-address"
                value={settings?.dnscrypt_listen_address ?? "127.0.0.1:5353"}
                disabled={!loaded || saving}
                onChange={(event) =>
                  setSettings((current) =>
                    current ? { ...current, dnscrypt_listen_address: event.target.value } : current,
                  )
                }
                onBlur={(event) =>
                  void save({ dnscrypt_listen_address: event.target.value.trim() }, "DNSCrypt resolver saved")
                }
              />
            </div>
            <div className="flex flex-col gap-2">
              <Label>Public resolver profile</Label>
              <Select
                value={settings?.dnscrypt_resolver ?? "cloudflare"}
                disabled={!loaded || saving}
                onValueChange={(value) =>
                  void save({ dnscrypt_resolver: value as "cloudflare" | "quad9" }, "DNSCrypt resolver profile saved")
                }
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="cloudflare">Cloudflare</SelectItem>
                  <SelectItem value="quad9">Quad9</SelectItem>
                </SelectContent>
              </Select>
            </div>
            {status?.dnscrypt_resolver && (
              <div className="flex flex-wrap gap-1.5">
                <Badge variant={status.dnscrypt_resolver.dnssec ? "secondary" : "outline"}>
                  DNSSEC {status.dnscrypt_resolver.dnssec ? "yes" : "no"}
                </Badge>
                <Badge variant={status.dnscrypt_resolver.no_logging ? "secondary" : "outline"}>
                  No-logging {status.dnscrypt_resolver.no_logging ? "yes" : "no"}
                </Badge>
                <Badge variant={status.dnscrypt_resolver.reverse_dns ? "secondary" : "outline"}>
                  Reverse DNS {status.dnscrypt_resolver.reverse_dns ? "yes" : "no"}
                </Badge>
              </div>
            )}
            <div className="grid gap-3 sm:grid-cols-3">
              <div className="flex items-center justify-between rounded-md border p-3">
                <Label htmlFor="dnscrypt-reverse">Require reverse DNS</Label>
                <Switch
                  id="dnscrypt-reverse"
                  checked={!!settings?.dnscrypt_require_reverse_dns}
                  disabled={!loaded || saving}
                  onCheckedChange={(value) =>
                    void save({ dnscrypt_require_reverse_dns: value }, "Reverse DNS requirement saved")
                  }
                />
              </div>
              <div className="flex items-center justify-between rounded-md border p-3">
                <Label htmlFor="dnscrypt-nolog">Require no-logging</Label>
                <Switch
                  id="dnscrypt-nolog"
                  checked={settings?.dnscrypt_require_nolog !== false}
                  disabled={!loaded || saving}
                  onCheckedChange={(value) =>
                    void save({ dnscrypt_require_nolog: value }, "No-logging requirement saved")
                  }
                />
              </div>
              <div className="flex items-center justify-between rounded-md border p-3">
                <Label htmlFor="dnscrypt-dnssec">Require DNSSEC</Label>
                <Switch
                  id="dnscrypt-dnssec"
                  checked={settings?.dnscrypt_require_dnssec !== false}
                  disabled={!loaded || saving}
                  onCheckedChange={(value) => void save({ dnscrypt_require_dnssec: value }, "DNSSEC requirement saved")}
                />
              </div>
            </div>
            <p className="text-xs text-muted-foreground">
              {dnsStatus?.installed ? "Installed" : "Not installed"} · {dnsStatus?.running ? "Running" : "Stopped"}
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <ExternalLinkIcon className="size-4 text-primary" /> Cloudflare Tunnel
            </CardTitle>
            <CardDescription>
              Publish the local HIVE UI through a temporary public trycloudflare.com hostname.
            </CardDescription>
          </CardHeader>
          <CardContent className="flex flex-col gap-4">
            <div className="flex items-center justify-between">
              <Label htmlFor="cloudflare-tunnel-enabled">Cloudflare quick tunnel</Label>
              <Switch
                id="cloudflare-tunnel-enabled"
                checked={!!settings?.cloudflare_tunnel_enabled}
                disabled={!loaded || saving}
                onCheckedChange={setCloudflareTunnel}
              />
            </div>
            <p className="text-xs text-muted-foreground">
              {status?.cloudflare?.installed ? "Installed" : "Not installed"} ·{" "}
              {status?.cloudflare?.running ? "Running" : "Stopped"}
            </p>
            {(() => {
              const tunnelUrl = safeHttpUrl(settings?.cloudflare_tunnel_url || status?.cloudflare.auth_url);
              if (!tunnelUrl) return null;
              return (
                <div className="flex items-center gap-2 rounded-md border p-2">
                  <span className="min-w-0 flex-1 truncate font-mono text-xs">{tunnelUrl}</span>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon-sm"
                    onClick={() => void navigator.clipboard.writeText(tunnelUrl)}
                  >
                    <CopyIcon className="size-3.5" />
                    <span className="sr-only">Copy tunnel URL</span>
                  </Button>
                  <Button type="button" variant="ghost" size="icon-sm" asChild>
                    <a href={tunnelUrl} target="_blank" rel="noreferrer">
                      <ExternalLinkIcon className="size-3.5" />
                      <span className="sr-only">Open tunnel URL</span>
                    </a>
                  </Button>
                </div>
              );
            })()}
          </CardContent>
        </Card>

        <Card className="lg:col-span-2">
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <SparklesIcon className="size-4 text-primary" /> Tailscale
            </CardTitle>
            <CardDescription>Private mesh overlay with browser-based authentication.</CardDescription>
          </CardHeader>
          <CardContent className="grid gap-4 md:grid-cols-[1fr_auto]">
            <div className="flex flex-col gap-4">
              <div className="flex items-center justify-between">
                <Label htmlFor="tailscale-enabled">Tailscale enabled</Label>
                <Switch
                  id="tailscale-enabled"
                  checked={!!settings?.tailscale_enabled}
                  disabled={!loaded || saving}
                  onCheckedChange={setTailscale}
                />
              </div>
              <div className="grid gap-3 sm:grid-cols-2">
                <div className="flex items-center justify-between rounded-md border p-3">
                  <Label htmlFor="tailscale-dns">Accept DNS</Label>
                  <Switch
                    id="tailscale-dns"
                    checked={!!settings?.tailscale_accept_dns}
                    disabled={!loaded || saving}
                    onCheckedChange={(v) => void save({ tailscale_accept_dns: v }, "Tailscale DNS setting saved")}
                  />
                </div>
                <div className="flex items-center justify-between rounded-md border p-3">
                  <Label htmlFor="tailscale-routes">Accept routes</Label>
                  <Switch
                    id="tailscale-routes"
                    checked={!!settings?.tailscale_accept_routes}
                    disabled={!loaded || saving}
                    onCheckedChange={(v) => void save({ tailscale_accept_routes: v }, "Tailscale route setting saved")}
                  />
                </div>
              </div>
              <p className="text-xs text-muted-foreground">
                {tailscaleStatus?.installed ? "Installed" : "Not installed"} ·{" "}
                {tailscaleStatus?.backend_state || "Unknown"}
              </p>
            </div>
            <div className="flex min-w-56 flex-col items-end justify-center gap-2">
              <Button
                type="button"
                variant="outline"
                disabled={!loaded || loggingIn}
                onClick={() => void startTailscaleLogin()}
              >
                {loggingIn ? "Starting login…" : "Login with Tailscale"}
              </Button>
              {safeHttpUrl(authUrl || tailscaleStatus?.auth_url) && (
                <Button type="button" variant="link" asChild>
                  <a href={safeHttpUrl(authUrl || tailscaleStatus?.auth_url)} target="_blank" rel="noreferrer">
                    Open web authorization <ExternalLinkIcon className="ml-1 size-3" />
                  </a>
                </Button>
              )}
            </div>
          </CardContent>
        </Card>
      </div>

      <Dialog
        open={conflicts.length > 0}
        onOpenChange={(open) => {
          if (!open) setConflicts([]);
        }}
      >
        <DialogContent className="sm:max-w-lg">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2 text-amber-500">
              <AlertTriangleIcon className="size-4" />
              Incompatible Network &amp; Privacy Settings
            </DialogTitle>
            <DialogDescription>
              HIVE blocked this configuration. Enable only combinations that share one clear route and DNS posture.
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-3">
            {conflicts.map((conflict) => (
              <div key={conflict.code} className="rounded-md border border-amber-500/30 bg-amber-500/5 p-3">
                <div className="text-sm font-medium">{conflict.title}</div>
                <p className="mt-1 text-xs text-muted-foreground">{conflict.reason}</p>
              </div>
            ))}
          </div>
          <DialogFooter>
            <Button type="button" variant="secondary" onClick={() => setConflicts([])}>
              Understood
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
