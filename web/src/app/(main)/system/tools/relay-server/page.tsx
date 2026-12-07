"use client";

import * as React from "react";

import { Server, Shield, CheckCircle, AlertTriangle, Globe, Network } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Separator } from "@/components/ui/separator";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Badge } from "@/components/ui/badge";
import { Switch } from "@/components/ui/switch";
import { api } from "@/lib/api";

export default function RelayServerPage() {
  const [servers, setServers] = React.useState<any[]>([
    { id: "google-dns-1", name: "Google DNS", ip: "8.8.8.8", port: 443, supportsDNSOH: true, supportsDNSSEC: true, noLogging: true, country: "US", latency: 30, bandwidth: 1000, uptime: 99.9 },
    { id: "cloudflare-1", name: "Cloudflare DNS", ip: "1.1.1.1", port: 443, supportsDNSOH: true, supportsDNSSEC: true, noLogging: true, country: "US", latency: 25, bandwidth: 1000, uptime: 99.9 },
    { id: "quad9-1", name: "Quad9 DNS", ip: "9.9.9.9", port: 443, supportsDNSOH: true, supportsDNSSEC: true, noLogging: true, country: "CH", latency: 45, bandwidth: 1000, uptime: 99.9 },
  ]);
  const [selectedRelay, setSelectedRelay] = React.useState<string | null>(null);
  const [loading, setLoading] = React.useState(false);

  const handleAddServer = () => {
    // Would open a dialog to add a new relay server
    console.log("Add relay server clicked");
  };

  const handleSelectServer = (server: any) => {
    setSelectedRelay(server);
  };

  const handleRemoveServer = (id: string) => {
    setServers(prev => prev.filter(s => s.id !== id));
    if (selectedRelay === id) setSelectedRelay(null);
  };

  const severityColor = (status: string) => {
    switch (status) {
      case "active": return "default";
      case "warning": return "warning";
      case "offline": return "destructive";
      default: return "secondary";
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4 border-b border-border pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Relay Server Management</h1>
          <p className="text-muted-foreground">Manage DNS over HTTPS relay servers for stealth traffic routing</p>
        </div>
        <Button variant="outline" onClick={handleAddServer}>
          Add Relay Server
        </Button>
      </div>

      <Tabs defaultValue="servers" className="w-full">
        <TabsList className="[&_[role=tab]]:border-b-[2px]">
          <TabsTrigger value="servers">Relay Servers</TabsTrigger>
          <TabsTrigger value="selection-criteria">Selection Criteria</TabsTrigger>
          <TabsTrigger value="monitoring">Monitoring</TabsTrigger>
        </TabsList>

        <TabsContent value="servers" className="mt-6">
          <div className="overflow-x-auto">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHeaderCell>Name</TableHeaderCell>
                  <TableHeaderCell>IP Address</TableHeaderCell>
                  <TableHeaderCell>Port</TableHeaderCell>
                  <TableHeaderCell>Country</TableHeaderCell>
                  <TableHeaderCell>DoH</TableHeaderCell>
                  <TableHeaderCell>DNSSEC</TableHeaderCell>
                  <TableHeaderCell>No Logging</TableHeaderCell>
                  <TableHeaderCell>Latency</TableHeaderCell>
                  <TableHeaderCell>Uptime</TableHeaderCell>
                  <TableHeaderCell>Status</TableHeaderCell>
                  <TableHeaderCell>Actions</TableHeaderCell>
                  <TableHeaderCell></TableHeaderCell>
                </TableRow>
              </TableHeader>
              <TableBody>
                {servers.map((server) => (
                  <TableRow key={server.id} className="border-b border-border">
                    <TableCell className="font-mono text-xs">{server.name}</td>
                    <TableCell className="font-mono text-xs">{server.ip}</td>
                    <TableCell className="font-mono text-xs">{server.port}</td>
                    <TableCell className="text-xs capitalize">{server.country}</td>
                    <TableCell className="text-xs">
                      <Badge variant={server.supportsDNSOH ? "default" : "secondary"}>
                        {server.supportsDNSOH ? "Yes" : "No"}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-xs">
                      <Badge variant={server.supportsDNSSEC ? "default" : "secondary"}>
                        {server.supportsDNSSEC ? "Yes" : "No"}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-xs">
                      <Badge variant={server.noLogging ? "default" : "destructive"}>
                        {server.noLogging ? "Yes" : "No"}
                      </Badge>
                    </TableCell>
                    <TableCell className="font-mono text-xs">{server.latency}ms</td>
                    <TableCell className="font-mono text-xs">{server.uptime}%</td>
                    <TableCell className="text-xs">
                      <Badge variant={severityColor(server.uptime > 99 ? "active" : server.latency > 100 ? "warning" : "offline")}>
                        {server.uptime > 99 ? "Active" : server.latency > 100 ? "Warning" : "Offline"}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-xs">
                      <Button size="sm" onClick={() => setSelectedRelay(server)}>Select</Button>
                      <Button variant="destructive" size="sm" onClick={() => handleRemoveServer(server.id)}>Delete</Button>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </Card>
        </TabsContent>

        <TabsContent value="selection-criteria" className="mt-6">
          <Card>
            <CardHeader>
              <CardTitle>Relay Selection Criteria</CardTitle>
              <CardDescription>Configure criteria for automatic relay server selection</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="flex items-center justify-between p-3 border rounded-lg">
                <div>
                  <Label>Require DNS over HTTPS</Label>
                  <p className="text-xs text-muted-foreground">Only use servers with DNS over HTTPS support</p>
                </div>
                <Switch defaultChecked />
              </div>
              <div className="flex items-center justify-between p-3 border rounded-lg">
                <div>
                  <Label>Require DNSSEC</Label>
                  <p className="text-xs text-muted-foreground">Only use servers with DNSSEC validation</p>
                </div>
                <Switch defaultChecked />
              </div>
              <div className="flex items-center justify-between p-3 border rounded-lg">
                <div>
                  <Label>Require No-Logging</Label>
                  <p className="text-xs text-muted-foreground">Only use servers with no-logging policy</p>
                </div>
                <Switch defaultChecked />
              </div>
              <div className="flex items-center justify-between p-3 border rounded-lg">
                <div>
                  <Label>Max Latency (ms)</Label>
                  <input className="border border-input bg-background rounded-md px-3 py-2 text-sm" type="number" value="100" />
                </div>
                <div className="flex items-center justify-between p-3 border rounded-lg">
                  <div>
                    <Label>Minimum Uptime (%)</Label>
                    <input className="border border-input bg-background rounded-md px-3 py-2 text-sm" type="number" value="99" />
                  </div>
                </div>
                <div className="flex items-center justify-between p-3 border rounded-lg">
                  <div>
                    <Label>Minimum Bandwidth (Mbps)</Label>
                    <input className="border border-input bg-background rounded-md px-3 py-2 text-sm" type="number" value="100" />
                  </div>
                </div>
              </CardContent>
            </Card>
          </TabsContent>

          <TabsContent value="monitoring" className="mt-6">
            <Card>
              <CardHeader>
                <CardTitle>Relay Server Monitoring</CardTitle>
                <CardDescription>Monitor relay server health and performance</CardDescription>
              </CardHeader>
              <CardContent>
                <div className="overflow-x-auto">
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHeaderCell>Server</TableHeaderCell>
                        <TableHeaderCell>Status</TableHeaderCell>
                        <TableHeaderCell>Latency</TableHeaderCell>
                        <TableHeaderCell>Uptime</TableHeaderCell>
                        <TableHeaderCell>Last Check</TableHeaderCell>
                        <TableHeaderCell>Actions</TableHeaderCell>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {servers.map((server) => (
                        <TableRow key={server.id} className="border-b border-border">
                          <TableCell className="font-mono text-xs">{server.name}</td>
                          <TableCell className="text-xs">
                            <Badge variant={server.uptime > 99 ? "default" : "secondary"}>
                              {server.uptime > 99 ? "Online" : "Offline"}
                            </Badge>
                          </TableCell>
                          <TableCell className="font-mono text-xs">{server.latency}ms</td>
                          <TableCell className="font-mono text-xs">{server.uptime}%</td>
                          <TableCell className="font-mono text-xs">just now</td>
                          <TableCell className="text-xs">
                            <Button variant="outline" size="sm">Test</Button>
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </div>
              </CardContent>
            </Card>
          </TabsContent>
        </Tabs>
      </div>
    </div>
  );
}
