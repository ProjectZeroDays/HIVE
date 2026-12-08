"use client";

import * as React from "react";

import { SearchIcon, UserIcon, ShieldAlertIcon, ClockIcon, NetworkIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Separator } from "@/components/ui/separator";
import { Switch } from "@/components/ui/switch";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { api } from "@/lib/api";

export default function SherlockPage() {
  const [username, setUsername] = React.useState("");
  const [platforms, setPlatforms] = React.useState("");
  const [results, setResults] = React.useState<any[]>([]);
  const [loading, setLoading] = React.useState(false);
  const [status, setStatus] = React.useState<"idle" | "scanning" | "complete" | "error">("idle");

  const handleSearch = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!username) return;
    setLoading(true);
    setStatus("scanning");
    try {
      const resp = await api.post("/api/skills/sherlock/search", { username, platforms });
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
          <h1 className="text-2xl font-bold tracking-tight">Sherlock</h1>
          <p className="text-muted-foreground">Username social media OSINT across platforms</p>
        </div>
        <Badge variant={status === "complete" ? "default" : status === "error" ? "destructive" : "secondary"}>
          {status.charAt(0).toUpperCase() + status.slice(1)}
        </Badge>
      </div>

      <Tabs defaultValue="search" className="w-full">
        <TabsList className="[&_[role=tab]]:border-b-[2px]">
          <TabsTrigger value="search">Username Search</TabsTrigger>
          <TabsTrigger value="results">Profiles</TabsTrigger>
          <TabsTrigger value="config">Configuration</TabsTrigger>
        </TabsList>

        <TabsContent value="search" className="mt-6">
          <Card>
            <CardHeader>
              <CardTitle>Sherlock Username Search</CardTitle>
              <CardDescription>Search across social media platforms for username existence and profile discovery</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <form onSubmit={handleSearch} className="flex flex-col gap-4 max-w-lg">
                <div className="flex flex-col gap-2">
                  <Label htmlFor="username">Target Username</Label>
                  <Input
                    id="username"
                    placeholder="johndoe"
                    value={username}
                    onChange={(e) => setUsername(e.target.value)}
                    disabled={loading}
                  />
                </div>
                <div className="flex flex-col gap-2">
                  <Label htmlFor="platforms">Platforms (optional, comma-separated)</Label>
                  <Input
                    id="platforms"
                    placeholder="twitter,github,instagram"
                    value={platforms}
                    onChange={(e) => setPlatforms(e.target.value)}
                    disabled={loading}
                  />
                  <p className="text-xs text-muted-foreground">Leave empty to search all available platforms</p>
                </div>
                <Button type="submit" disabled={loading || !username} className="w-full">
                  {loading ? "Searching..." : "Run Sherlock Search"}
                </Button>
                <p className="text-xs text-muted-foreground">
                  Requires Byzantine consensus approval. All searches are logged for audit.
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
                  <UserIcon className="h-4 w-4" /> Profiles Found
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
                <CardTitle>Sherlock Search Results</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead>
                      <tr>
                        <th className="text-left pb-2">Platform</th>
                        <th className="text-left pb-2">Username</th>
                        <th className="text-left pb-2">Profile URL</th>
                        <th className="text-left pb-2">Exists</th>
                      </tr>
                    </thead>
                    <tbody>
                      {results.map((r, i) => (
                        <tr key={i} className="border-b border-border">
                          <td className="py-2">{r.platform || "—"}</td>
                          <td className="py-2">{r.username || "—"}</td>
                          <td className="py-2">{r.url || "—"}</td>
                          <td className="py-2">{r.exists ? "Yes" : "No"}</td>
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
              <CardTitle>Sherlock Configuration</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="flex items-center justify-between p-3 border rounded-lg">
                <div>
                  <Label>Enable Sherlock Search</Label>
                  <p className="text-xs text-muted-foreground">Username social media OSINT</p>
                </div>
                <Switch defaultChecked />
              </div>
              <div className="flex items-center justify-between p-3 border rounded-lg">
                <div>
                  <Label>Platform Timeout (seconds)</Label>
                  <p className="text-xs text-muted-foreground">Per-platform request timeout</p>
                </div>
                <Input type="number" defaultValue="10" />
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
