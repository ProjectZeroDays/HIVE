"use client";

import * as React from "react";

import { Monitor, ShieldAlert, Clock, Network, Play, StopCircle, RefreshCw } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Separator } from "@/components/ui/separator";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { api } from "@/lib/api";

export default function C2ImplantPage() {
  const [implants, setImplants] = React.useState<any[]>([]);
  const [loading, setLoading] = React.useState(true);
  const [selectedImplant, setSelectedImplant] = React.useState<string | null>(null);

  React.useEffect(() => {
    fetchImplants();
  }, []);

  const fetchImplants = async () => {
    try {
      const resp = await api.get("/api/c2/implants");
      setImplants(resp.data || []);
    } catch (err) {
      console.error("Failed to fetch implants", err);
    } finally {
      setLoading(false);
    }
  };

  const addTask = async (implantId: string, type: string, command: string) => {
    try {
      await api.post("/api/c2/task", { implant_id: implantId, type, command });
      fetchImplants();
    } catch (err) {
      console.error("Failed to add task", err);
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4 border-b border-border pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">C2 Implant Management</h1>
          <p className="text-muted-foreground">Covert command and control for field implants</p>
        </div>
        <Badge variant={loading ? "secondary" : "default"}>
          {loading ? "Loading..." : `${implants.length} Implants`}
        </Badge>
      </div>

      {loading && (
        <div className="flex items-center justify-center py-12">
          <RefreshCw className="w-8 h-8 animate-spin" />
        </div>
      )}

      {!loading && implants.length === 0 && (
        <Card>
          <CardContent className="text-center py-12">
            <Monitor className="w-12 h-12 mx-auto text-muted-foreground mb-4" />
            <h3 className="font-semibold">No Implants</h3>
            <p className="text-muted-foreground">No implants have checked in yet.</p>
          </CardContent>
        </Card>
      )}

      {!loading && implants.length > 0 && (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          {implants.map((implant) => (
            <Card key={implant.id} className="hover:border-primary/50 transition-colors">
              <CardHeader className="flex flex-row items-center justify-between pb-2">
                <CardTitle className="text-sm font-semibold">{implant.hostname}</CardTitle>
                <Badge variant={implant.status === "active" ? "default" : "secondary"}>
                  {implant.status}
                </Badge>
              </CardHeader>
              <CardContent className="space-y-3">
                <div className="text-sm">
                  <div className="flex justify-between text-muted-foreground">
                    <span>ID</span>
                    <span className="font-mono text-xs">{implant.id}</span>
                  </div>
                  <div className="flex justify-between text-muted-foreground">
                    <span>IP</span>
                    <span>{implant.ip}</span>
                  </div>
                  <div className="flex justify-between text-muted-foreground">
                    <span>OS/Arch</span>
                    <span>{implant.os} / {implant.arch}</span>
                  </div>
                  <div className="flex justify-between text-muted-foreground">
                    <span>Last Seen</span>
                    <span>{implant.last_seen}</span>
                  </div>
                  <div className="flex justify-between text-muted-foreground">
                    <span>Encryption</span>
                    <span className="font-mono text-xs">{implant.encryption?.slice(0, 16)}...</span>
                  </div>
                </div>
                <Separator />
                <div className="flex gap-2">
                  <Button
                    size="sm"
                    onClick={() => setSelectedImplant(implant.id)}
                    className="w-full"
                  >
                    Manage
                  </Button>
                  <Button
                    size="sm"
                    variant="outline"
                    onClick={() => addTask(implant.id, "shell", "whoami")}
                  >
                    Task
                  </Button>
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}

      {selectedImplant && (
        <div className="mt-6">
          <div className="flex items-center gap-2 mb-4">
            <Button variant="outline" size="sm" onClick={() => setSelectedImplant(null)}>
              ← Back
            </Button>
            <h2 className="text-xl font-bold">Implant: {selectedImplant}</h2>
          </div>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            <Card>
              <CardHeader>
                <CardTitle>Send Task</CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <form className="space-y-4">
                  <div className="flex flex-col gap-2">
                    <Label>Task Type</Label>
                    <select className="border border-input bg-background rounded-md px-3 py-2 text-sm">
                      <option value="shell">Shell Command</option>
                      <option value="file_upload">File Upload</option>
                      <option value="file_download">File Download</option>
                      <option value="screenshot">Screenshot</option>
                      <option value="keylogger">Keylogger</option>
                    </select>
                  </div>
                  <div className="flex flex-col gap-2">
                    <Label>Command</Label>
                    <input className="border border-input bg-background rounded-md px-3 py-2 text-sm" />
                  </div>
                  <Button type="button" className="w-full">
                    Send Task
                  </Button>
                </form>
              </CardContent>
            </Card>
            <Card>
              <CardHeader>
                <CardTitle>Task Results</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="h-64 overflow-y-auto border border-input rounded-md p-3 text-sm font-mono text-muted-foreground">
                  No results yet.
                </div>
              </CardContent>
            </Card>
          </div>
        </div>
      )}
    </div>
  );
}
