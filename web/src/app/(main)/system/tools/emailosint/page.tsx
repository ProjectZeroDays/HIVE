"use client";

import * as React from "react";

import { SearchIcon, MailIcon, ShieldAlertIcon, ClockIcon, NetworkIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Separator } from "@/components/ui/separator";
import { Switch } from "@/components/ui/switch";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { api } from "@/lib/api";

export default function EmailOSINTPage() {
  const [domain, setDomain] = React.useState("");
  const [results, setResults] = React.useState<any[]>([]);
  const [loading, setLoading] = React.useState(false);
  const [status, setStatus] = React.useState<"idle" | "scanning" | "complete" | "error">("idle");

  const handleSearch = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!domain) return;
    setLoading(true);
    setStatus("scanning");
    try {
      // Call HIVE API for emailosint query
      const resp = await api.post("/api/skills/emailosint/query", { domain });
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
          <h1 className="text-2xl font-bold tracking-tight">EmailOSINT</h1>
          <p className="text-muted-foreground">Email-based OSINT reconnaissance via emailosint.org</p>
        </div>
        <Badge variant={status === "complete" ? "default" : status === "error" ? "destructive" : "secondary"}>
          {status.charAt(0).toUpperCase() + status.slice(1)}
        </Badge>
      </div>

      <Tabs defaultValue="query" className="w-full">
        <TabsList className="[&_[role=tab]]:border-b-[2px]">
          <TabsTrigger value="query">Query</TabsTrigger>
          <TabsTrigger value="results">Results</TabsTrigger>
          <TabsTrigger value="config">Configuration</TabsTrigger>
        </TabsList>

        <TabsContent value="query" className="mt-6">
          <Card>
            <CardHeader>
              <CardTitle>Email Domain Query</CardTitle>
              <CardDescription>Enter a domain to discover associated email addresses via emailosint.org</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <form onSubmit={handleSearch} className="flex flex-col gap-4 max-w-md">
                <div className="flex flex-col gap-2">
                  <Label htmlFor="domain">Target Domain</Label>
                  <Input
                    id="domain"
                    placeholder="example.com"
                    value={domain}
                    onChange={(e) => setDomain(e.target.value)}
                    disabled={loading}
                  />
                </div>
                <Button type="submit" disabled={loading || !domain} className="w-full">
                  {loading ? "Querying..." : "Run EmailOSINT Query"}
                </Button>
                <p className="text-xs text-muted-foreground">
                  Requires Byzantine consensus approval. All queries are logged for audit.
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
                  <MailIcon className="h-4 w-4" /> Emails Discovered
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
                <CardTitle>Query Results</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead>
                      <tr>
                        <th className="text-left pb-2">Email</th>
                        <th className="text-left pb-2">Source</th>
                        <th className="text-left pb-2">Breach</th>
                        <th className="text-left pb-2">Confidence</th>
                      </tr>
                    </thead>
                    <tbody>
                      {results.map((r, i) => (
                        <tr key={i} className="border-b border-border">
                          <td className="py-2">{r.email || "—"}</td>
                          <td className="py-2">{r.source || "emailosint.org"}</td>
                          <td className="py-2">{r.breach || "No"}</td>
                          <td className="py-2">{r.confidence || "medium"}</td>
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
              <CardTitle>EmailOSINT Configuration</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="flex items-center justify-between p-3 border rounded-lg">
                <div>
                  <Label>Enable EmailOSINT</Label>
                  <p className="text-xs text-muted-foreground">Query emailosint.org for email reconnaissance</p>
                </div>
                <Switch defaultChecked />
              </div>
              <div className="flex items-center justify-between p-3 border rounded-lg">
                <div>
                  <Label>Rate Limit (queries/min)</Label>
                  <p className="text-xs text-muted-foreground">Consensus-approved rate limiting</p>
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
                  <Label>DNS Leak Protection</Label>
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
