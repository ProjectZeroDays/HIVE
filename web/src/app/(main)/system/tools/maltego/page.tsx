"use client";

import * as React from "react";

import { ShareIcon, LayersIcon, ShieldAlertIcon, ClockIcon, NetworkIcon } from "lucide-react";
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

export default function MaltegoPage() {
  const [entity, setEntity] = React.useState("");
  const [entityType, setEntityType] = React.useState("domain");
  const [results, setResults] = React.useState<any[]>([]);
  const [loading, setLoading] = React.useState(false);
  const [status, setStatus] = React.useState<"idle" | "scanning" | "complete" | "error">("idle");

  const handleTransform = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!entity) return;
    setLoading(true);
    setStatus("scanning");
    try {
      const resp = await api.post("/api/skills/maltego/transform", { entity, entityType });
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
          <h1 className="text-2xl font-bold tracking-tight">Maltego</h1>
          <p className="text-muted-foreground">Link analysis & entity relationship mapping</p>
        </div>
        <Badge variant={status === "complete" ? "default" : status === "error" ? "destructive" : "secondary"}>
          {status.charAt(0).toUpperCase() + status.slice(1)}
        </Badge>
      </div>

      <Tabs defaultValue="transform" className="w-full">
        <TabsList className="[&_[role=tab]]:border-b-[2px]">
          <TabsTrigger value="transform">Entity Transform</TabsTrigger>
          <TabsTrigger value="results">Entity Map</TabsTrigger>
          <TabsTrigger value="config">Configuration</TabsTrigger>
        </TabsList>

        <TabsContent value="transform" className="mt-6">
          <Card>
            <CardHeader>
              <CardTitle>Maltego Entity Transform</CardTitle>
              <CardDescription>Perform link analysis on a target entity using Maltego transforms</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <form onSubmit={handleTransform} className="flex flex-col gap-4 max-w-lg">
                <div className="grid grid-cols-2 gap-4">
                  <div className="flex flex-col gap-2">
                    <Label htmlFor="entity">Target Entity</Label>
                    <Input
                      id="entity"
                      placeholder="example.com"
                      value={entity}
                      onChange={(e) => setEntity(e.target.value)}
                      disabled={loading}
                    />
                  </div>
                  <div className="flex flex-col gap-2">
                    <Label htmlFor="entityType">Entity Type</Label>
                    <Select value={entityType} onValueChange={setEntityType} disabled={loading}>
                      <SelectTrigger>
                        <SelectValue placeholder="Select type" />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="domain">Domain</SelectItem>
                        <SelectItem value="ip">IP Address</SelectItem>
                        <SelectItem value="person">Person</SelectItem>
                        <SelectItem value="organization">Organization</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                </div>
                <Button type="submit" disabled={loading || !entity} className="w-full">
                  {loading ? "Transforming..." : "Run Maltego Transform"}
                </Button>
                <p className="text-xs text-muted-foreground">
                  Requires Byzantine consensus approval. All transforms are logged for audit.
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
                  <LayersIcon className="h-4 w-4" /> Entities Mapped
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
                <CardTitle>Entity Relationship Map</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead>
                      <tr>
                        <th className="text-left pb-2">Source Entity</th>
                        <th className="text-left pb-2">Relationship</th>
                        <th className="text-left pb-2">Target Entity</th>
                        <th className="text-left pb-2">Confidence</th>
                      </tr>
                    </thead>
                    <tbody>
                      {results.map((r, i) => (
                        <tr key={i} className="border-b border-border">
                          <td className="py-2">{r.source || "—"}</td>
                          <td className="py-2">{r.relationship || "—"}</td>
                          <td className="py-2">{r.target || "—"}</td>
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
              <CardTitle>Maltego Configuration</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="flex items-center justify-between p-3 border rounded-lg">
                <div>
                  <Label>Enable Maltego Transforms</Label>
                  <p className="text-xs text-muted-foreground">Link analysis & entity mapping</p>
                </div>
                <Switch defaultChecked />
              </div>
              <div className="flex items-center justify-between p-3 border rounded-lg">
                <div>
                  <Label>Allowed Transforms</Label>
                  <p className="text-xs text-muted-foreground">Comma-separated transform names</p>
                </div>
                <Input defaultValue="DomainToIP, IPToDomain, DomainToEmail, PersonToEmail" />
              </div>
              <div className="flex items-center justify-between p-3 border rounded-lg">
                <div>
                  <Label>Require Consensus</Label>
                  <p className="text-xs text-muted-foreground">Byzantine fault-tolerant approval</p>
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
