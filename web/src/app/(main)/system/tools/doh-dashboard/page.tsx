"use client";

import * as React from "react";

import { Shield, Network, Globe, Key, CheckCircle, AlertTriangle } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Separator } from "@/components/ui/separator";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Badge } from "@/components/ui/badge";
import { Switch } from "@/components/ui/switch";
import { Slider } from "@/components/ui/slider";
import { api } from "@/lib/api";

export default function DoHDashboardPage() {
  const [config, setConfig] = React.useState<any>({
    enabled: true,
    endpoint: "https://dns.google/resolve",
    dohServers: [
      { name: "Google DNS", endpoint: "https://dns.google/resolve", supportsDNSSEC: true, noLogging: true, ipAddress: "8.8.8.8", country: "US", latency: 30 },
      { name: "Cloudflare DNS", endpoint: "https://cloudflare-dns.com/dns-query", supportsDNSSEC: true, noLogging: true, ipAddress: "1.1.1.1", country: "US", latency: 25 },
      { name: "Quad9 DNS", endpoint: "https://dns.quad9.net/dns-query", supportsDNSSEC: true, noLogging: true, ipAddress: "9.9.9.9", country: "CH", latency: 45 },
    ],
    defaultServer: "dns.google",
    enableTunneling: true,
    maxPacketSize: 1024,
    requestTimeout: 5000,
  });
  const [tunnelStatus, setTunnelStatus] = React.useState<{ connected: boolean; bytesSent: number; bytesReceived: number; lastPing: number }>({
    connected: false,
    bytesSent: 0,
    bytesReceived: 0,
    lastPing: 0,
  });
  const [loading, setLoading] = React.useState(false);

  const handleSave = async () => {
    setLoading(true);
    try {
      await api.post("/api/skills/stealth/setup", config);
      setLoading(false);
    } catch (err) {
      console.error("Failed to save config", err);
    }
  };

  const handleToggleTunnel = async () => {
    setLoading(true);
    try {
      const resp = await api.post("/api/skills/stealth/toggle-tunnel", { enabled: !tunnelStatus.connected });
      setConfig(prev => ({ ...prev, enableTunneling: resp.data.enabled }));
      setTunnelStatus(prev => ({ ...prev, connected: resp.data.enabled }));
    } catch (err) {
      console.error("Failed to toggle tunnel", err);
    } finally {
      setLoading(false);
    }
  };

  const handleTestConnection = async () => {
    setLoading(true);
    try {
      const resp = await api.post("/api/skills/stealth/test-connection", { endpoint: config.endpoint });
      setTunnelStatus(prev => ({ ...prev, connected: resp.data.connected, lastPing: resp.data.latency }));
    } catch (err) {
      console.error("Test connection failed", err);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4 border-b border-border pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">DNS over HTTPS Setup</h1>
          <p className="text-muted-foreground">Configure DNS over HTTPS for stealth traffic routing through Google DNS</p>
        </div>
        <Badge variant={tunnelStatus.connected ? "default" : "secondary"}>
          {tunnelStatus.connected ? "Tunnel Active" : "Disconnected"}
        </Badge>
      </div>

      <Tabs defaultValue="config" className="w-full">
        <TabsList className="[&_[role=tab]]:border-b-[2px]">
          <TabsTrigger value="config">Configuration</TabsTrigger>
          <TabsTrigger value="servers">DNS Servers</TabsTrigger>
          <TabsTrigger value="tunnel">Tunnel Status</TabsTrigger>
        </TabsList>

        <TabsContent value="config" className="mt-6">
          <Card>
            <CardHeader>
              <CardTitle>DNS over HTTPS Configuration</CardTitle>
              <CardDescription>Configure DNS over HTTPS settings for stealth traffic routing</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="flex flex-col gap-2">
                <Label htmlFor="endpoint">DNS over HTTPS Endpoint</Label>
                <Input
                  id="endpoint"
                  type="url"
                  placeholder="https://dns.google/resolve"
                  value={config.endpoint}
                  onChange={(e) => setConfig(prev => ({ ...prev, endpoint: e.target.value }))}
                />
              </div>
              <div className="flex items-center gap-2">
                <Switch
                  checked={config.enableTunneling}
                  onCheckedChange={(checked) => setConfig(prev => ({ ...prev, enableTunneling: checked }))}
                />
                <Label>Enable DNS over HTTPS Tunneling</Label>
              </div>
              <div className="flex flex-col gap-2">
                <Label>Maximum Packet Size (bytes)</Label>
                <input
                  type="number"
                  value={config.maxPacketSize}
                  onChange={(e) => setConfig(prev => ({ ...prev, maxPacketSize: parseInt(e.target.value) || 1024 }))}
                  className="border border-input bg-background rounded-md px-3 py-2 text-sm"
                />
              </div>
              <div className="flex flex-col gap-2">
                <Label htmlFor="requestTimeout">Request Timeout (ms)</Label>
                <input
                  type="number"
                  value={config.requestTimeout}
                  onChange={(e) => setConfig(prev => ({ ...prev, requestTimeout: parseInt(e.target.value) || 5000 }))}
                  className="border border-input bg-background rounded-md px-3 py-2 text-sm"
                />
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="servers" className="mt-6">
          <Card>
            <CardHeader>
              <CardTitle>DNS over HTTPS Servers</CardTitle>
              <CardDescription>Configure DNS servers with DNSSEC support and no-logging policy</CardDescription>
            </CardHeader>
            <CardContent>
              <div className="overflow-x-auto">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHeaderCell>Name</TableHeaderCell>
                      <TableHeaderCell>Endpoint</TableHeaderCell>
                      <TableHeaderCell>IP Address</TableHeaderCell>
                      <TableHeaderCell>Country</TableHeaderCell>
                      <TableHeaderCell>DNSSEC</TableHeaderCell>
                      <TableHeaderCell>No Logging</TableHeaderCell>
                      <TableHeaderCell>Latency</TableHeaderCell>
                      <TableHeaderCell>Active</TableHeaderCell>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {config.dohServers.map((s: any, i: number) => (
                      <TableRow key={i} className="border-b border-border">
                        <TableCell className="font-mono text-xs">{s.name}</TableCell>
                        <TableCell className="font-mono text-xs">{s.endpoint}</TableCell>
                        <TableCell className="font-mono text-xs">{s.ipAddress}</TableCell>
                        <TableCell className="text-xs capitalize">{s.country}</TableCell>
                        <TableCell className="text-xs">
                          <Badge variant={s.supportsDNSSEC ? "default" : "secondary"}>
                            {s.supportsDNSSEC ? "Enabled" : "Disabled"}
                          </Badge>
                        </TableCell>
                        <TableCell className="text-xs">
                          <Badge variant={s.noLogging ? "default" : "secondary"}>
                            {s.noLogging ? "Enabled" : "Disabled"}
                          </Badge>
                        </TableCell>
                        <TableCell className="font-mono text-xs">{s.latency}ms</TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="tunnel" className="mt-6">
          <Card>
            <CardHeader>
              <CardTitle>Tunnel Status</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                <Card>
                  <CardHeader>
                    <CardTitle className="flex items-center gap-2">
                      <Network className="h-4 w-4" /> Connection Status
                    </CardTitle>
                  </CardHeader>
                  <CardContent>
                    <div className="flex items-center gap-2">
                      <Badge variant={tunnelStatus.connected ? "default" : "secondary"}>
                        {tunnelStatus.connected ? "Connected" : "Disconnected"}
                      </Badge>
                    </div>
                  </CardContent>
                </Card>
                <Card>
                  <CardHeader>
                    <CardTitle className="text-sm font-medium">Bytes Sent</CardTitle>
                  </CardHeader>
                  <CardContent>
                    <p className="font-mono text-sm">{tunnelStatus.bytesSent}</p>
                  </CardContent>
                </Card>
                <Card>
                  <CardHeader>
                    <CardTitle className="text-sm font-medium">Last Ping</CardTitle>
                  </CardHeader>
                  <CardContent>
                    <p className="font-mono text-sm">{tunnelStatus.lastPing}ms</p>
                  </CardContent>
                </Card>
              </div>
              <div className="flex gap-2">
                <Button
                  onClick={handleToggleTunnel}
                  disabled={loading}
                  variant={tunnelStatus.connected ? "destructive" : "default"}
                >
                  {tunnelStatus.connected ? "Disconnect Tunnel" : "Connect Tunnel"}
                </Button>
                <Button onClick={handleTestConnection} disabled={loading}>
                  Test Connection
                </Button>
              </div>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  );
}
