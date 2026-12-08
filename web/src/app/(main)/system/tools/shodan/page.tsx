"use client";

import * as React from "react";

import { SearchIcon, ServerIcon, ShieldAlertIcon, ClockIcon, NetworkIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Separator } from "@/components/ui/separator";
import { Switch } from "@/components/ui/switch";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { api } from "@/lib/api";

export default function ShodanPage() {
  const [target, setTarget] = React.useState("");
  const [queryType, setQueryType] = React.useState("ip");
  const [apiKey, setApiKey] = React.useState("");
  const [results, setResults] = React.useState<any[]>([]);
  const [loading, setLoading] = React.useState(false);
  const [status, setStatus] = React.useState<"idle" | "scanning" | "complete" | "error">("idle");

  const handleSearch = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!target || !apiKey) return;
    setLoading(true);
    setStatus("scanning");
    try {
      const resp = await api.post("/api/skills/shodan-io/query", { target, queryType, apiKey });
      setResults(resp.data.results || []);
      setStatus("complete");
    } catch (err) {
      setStatus("error");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4 border-b border-border pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Shodan.io</h1>
          <p className="text-muted-foreground">Internet-wide device discovery & service scanning</p>
        </div>
        <Badge variant={status === "complete" ? "default" : status === "error" ? "destructive" : "secondary"}>
          {status.charAt(0).toUpperCase() + status.slice(1)}
        </Badge>
      </div>

      <Tabs defaultValue="query" className="w-full">
        <TabsList className="[&_[role=tab]]:border-b-[2px]">
          <TabsTrigger value="query">Device Query</TabsTrigger>
          <TabsTrigger value="results">Devices</TabsTrigger>
          <TabsTrigger value="config">Configuration</TabsTrigger>
        </TabsList>

        <TabsContent value="query" className="mt-6">
          <Card>
            <CardHeader>
              <CardTitle>Shodan.io Device Query</CardTitle>
              <CardDescription>Search for internet-connected devices, services, and vulnerabilities via Shodan API</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <form onSubmit={handleSearch} className="flex flex-col gap-4 max-w-lg">
                <div className="flex flex-col gap-2">
                  <Label htmlFor="apiKey">Shodan API Key</Label>
                  <Input
                    id="apiKey"
                    type="password"
                    placeholder="Enter Shodan API key"
                    value={apiKey}
                    onChange={(e) => setApiKey(e.target.value)}
                    disabled={loading}
                  />
                </div>
                <div className="grid grid-cols-2 gap-4">
                  <div className="flex flex-col gap-2">
                    <Label htmlFor="target">Target IP / Domain</Label>
                    <Input
                      id="target"
                      placeholder="8.8.8.8 or example.com"
                      value={target}
                      onChange={(e) => setTarget(e.target.value)}
                      disabled={loading}
                    />
                  </div>
                  <div className="flex flex-col gap-2">
                    <Label htmlFor="queryType">Query Type</Label>
                    <Select value={queryType} onValueChange={setQueryType} disabled={loading}>
                      <SelectTrigger>
                        <SelectValue placeholder="Select type" />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="ip">IP Address</SelectItem>
                        <SelectItem value="domain">Domain</SelectItem>
                        <SelectItem value="org">Organization</SelectItem>
                        <SelectItem value="port">Port</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                </div>
                <Button type="submit" disabled={loading || !target || !apiKey} className="w-full">
                  {loading ? "Querying..." : "Run Shodan Query"}
                </Button>
                <p className="text-xs text-muted-foreground">
                  Requires Byzantine consensus approval and valid API key. All queries are logged for audit.
                </p>
              </form>
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="results" className="mt-6">
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <ServerIcon className="h-4 w-4" /> Devices Found
                </CardTitle>
              </CardHeader>
              <CardContent>
                <p className="text-2xl font-bold">{results.length}</p>
              </CardContent>
            </Card>
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <ShieldAlertIcon className="h-4 w-4" /> Consensus Status
                </CardTitle>
              </CardHeader>
              <CardContent>
                <p className="text-sm">{status}</p>
              </CardContent>
            </Card>
          </div>
          {results.length > 0 && (
            <Card className="mt-4">
              <CardHeader>
                <CardTitle>Shodan Query Results</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead>
                      <tr>
                        <th className="text-left pb-2">IP Address</th>
                        <th className="text-left pb-2">Port</th>
                        <th className="text-left pb-2">Service</th>
                        <th className="text-left pb-2">Vulnerable</th>
                      </tr>
                    </thead>
                    <tbody>
                      {results.map((r, i) => (
                        <tr key={i} className="border-b border-border">
                          <td className="py-2">{r.ip || "—"}</td>
                          <td className="py-2">{r.port || "—"}</td>
                          <td className="py-2">{r.service || "—"}</td>
                          <td className="py-2">{r.vulnerable ? "Yes" : "No"}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </CardContent>
            </Card>
          )}
        </TabsContent>

        <TabsContent value="config" className="mt-6">
          <Card>
            <CardHeader>
              <CardTitle>Shodan.io Configuration</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="flex items-center justify-between p-3 border rounded-lg">
                <div>
                  <Label>Enable Shodan Queries</Label>
                  <p className="text-xs text-muted-foreground">Internet device discovery via Shodan API</p>
                </div>
                <Switch defaultChecked />
              </div>
              <div className="flex items-center justify-between p-3 border rounded-lg">
                <div>
                  <Label>Query Rate Limit</Label>
                  <p className="text-xs text-muted-foreground">Queries per minute</p>
                </div>
                <Input type="number" defaultValue="5" />
              </div>
              <div className="flex items-center justify-between p-3 border rounded-lg">
                <div>
                  <Label>Require Consensus</Label>
                  <p className="text-xs text-muted-foreground">Byzantine fault-tolerant approval</p>
                </div>
                <Switch defaultChecked />
              </div>
              <div className="flex items-center justify-between p-3 border rounded-lg">
                <div>
                  <Label>Route Through Tor</Label>
                  <p className="text-xs text-muted-foreground">Route all queries through Tor/DNSrypt</p>
                </div>
                <Switch defaultChecked />
              </div>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  );
}
