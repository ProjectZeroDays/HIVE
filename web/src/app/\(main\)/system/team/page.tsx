"use client";

import * as React from "react";

import { Users, Shield, Monitor, RefreshCw, AlertTriangle, Settings } from "lucide-react";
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

export default function TeamManagementPage() {
  const [members, setMembers] = React.useState<any[]>([]);
  const [resources, setResources] = React.useState<any>({});
  const [mode, setMode] = React.useState("medium");
  const [loading, setLoading] = React.useState(true);

  React.useEffect(() => {
    fetchTeamStatus();
    setInterval(fetchTeamStatus, 5000);
  }, []);

  const fetchTeamStatus = async () => {
    try {
      const resp = await api.get("/api/team/status");
      setMembers(Object.values(resp.data.members || {}));
      setResources(resp.data.resources || {});
    } catch (err) {
      console.error("Failed to fetch team status", err);
    } finally {
      setLoading(false);
    }
  };

  const handleModeChange = async (newMode: string) => {
    setMode(newMode);
    try {
      await api.post("/api/team/sync-stealth", {
        mode: newMode,
        beaconInterval: newMode === "slow" ? 3600 : newMode === "fast" ? 120 : newMode === "aggressive" ? 30 : 600,
        proxyChains: newMode === "slow" ? 3 : newMode === "fast" ? 1 : newMode === "aggressive" ? 0 : 2,
        torRouting: newMode !== "aggressive",
        dnsEncryption: newMode !== "aggressive",
        dnssecRequired: newMode !== "aggressive",
        riskTolerance: newMode === "slow" ? "low" : newMode === "fast" ? "high" : newMode === "aggressive" ? "extreme" : "medium"
      });
    } catch (err) {
      console.error("Failed to sync stealth settings", err);
    }
  };

  const handleAddMember = async () => {
    // Would open a modal to add a new team member
    console.log("Add member clicked");
  };

  const severityColor = (severity: string) => {
    switch (severity?.toLowerCase()) {
      case "critical": return "destructive";
      case "high": return "destructive";
      case "medium": return "warning";
      case "low": return "secondary";
      default: return "outline";
    }
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center py-12">
        <RefreshCw className="w-8 h-8 animate-spin" />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4 border-b border-border pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Team Management</h1>
          <p className="text-muted-foreground">Manage team members, resources, and operation modes</p>
        </div>
        <Badge variant={members.length >= 4 ? "destructive" : "default"}>
          {members.length}/4 Members
        </Badge>
      </div>

      <Tabs defaultValue="overview" className="w-full">
        <TabsList className="[&_[role=tab]]:border-b-[2px]">
          <TabsTrigger value="overview">Team Overview</TabsTrigger>
          <TabsTrigger value="resources">Resource Pool</TabsTrigger>
          <TabsTrigger value="modes">Operation Modes</TabsTrigger>
          <TabsTrigger value="evasive">Evasive Maneuvers</TabsTrigger>
        </TabsList>

        <TabsContent value="overview" className="mt-6">
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <Users className="h-4 w-4" /> Team Members
                </CardTitle>
                <CardDescription>{members.length} active members</CardDescription>
              </CardHeader>
              <CardContent>
                <div className="space-y-3">
                  {members.length > 0 ? (
                    members.map((m: any) => (
                      <div key={m.id} className="flex items-center justify-between p-2 border rounded-md bg-muted">
                        <div>
                          <div className="font-medium">{m.username}</td>
                          <div className="text-xs text-muted-foreground">{m.role}</td>
                        </div>
                        <Badge variant={m.isOnline ? "default" : "secondary"}>
                          {m.isOnline ? "Online" : "Offline"}
                        </Badge>
                      </div>
                    ))
                  ) : (
                    <p className="text-muted-foreground text-sm">No team members</p>
                  )}
                  <Button variant="outline" onClick={handleAddMember} className="w-full mt-4">
                    Add Team Member
                  </Button>
                </div>
              </CardContent>
            </Card>
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <Monitor className="h-4 w-4" /> Resource Pool
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="grid grid-cols-2 gap-4">
                  <div className="p-3 border rounded-lg">
                    <p className="text-xs text-muted-foreground">CPU Cores</p>
                    <p className="text-xl font-bold">{resources.totalCpuCores || 0}</td>
                  </div>
                  <div className="p-3 border rounded-lg">
                    <p className="text-xs text-muted-foreground">RAM (GB)</p>
                    <p className="text-xl font-bold">{resources.totalRamGB || 0}</td>
                  </div>
                  <div className="p-3 border rounded-lg">
                    <p className="text-xs text-muted-foreground">GPU Memory</p>
                    <p className="text-xl font-bold">{resources.totalGPU || 0}</td>
                  </div>
                  <div className="p-3 border rounded-lg">
                    <p className="text-xs text-muted-foreground">Network (Mbps)</p>
                    <p className="text-xl font-bold">{resources.totalNetwork || 0}</td>
                  </div>
                </div>
                <div className="flex justify-between mt-4">
                  <span className="text-xs text-muted-foreground">Available CPU</span>
                  <span className="font-mono text-sm">{resources.availableCpuCores || 0}</td>
                </div>
                <div className="flex justify-between">
                  <span className="text-xs text-muted-foreground">Available RAM</span>
                  <span className="font-mono text-sm">{resources.availableRamGB || 0}</td>
                </div>
              </CardContent>
            </Card>
          </div>
        </TabsContent>

        <TabsContent value="resources" className="mt-6">
          <Card>
            <CardHeader>
              <CardTitle>Resource Allocation</CardTitle>
              <CardDescription>View resource allocation across team members</CardDescription>
            </CardHeader>
            <CardContent>
              <div className="overflow-x-auto">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHeaderCell>Member</TableHeaderCell>
                      <TableHeaderCell>Role</TableHeaderCell>
                      <TableHeaderCell>CPU</TableHeaderCell>
                      <TableHeaderCell>RAM</TableHeaderCell>
                      <TableHeaderCell>GPU</TableHeaderCell>
                      <TableHeaderCell>Network</TableHeaderCell>
                      <TableHeaderCell>Tasks</TableHeaderCell>
                      <TableHeaderCell>Status</TableHeaderCell>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {members.map((m: any) => (
                      <TableRow key={m.id} className="border-b border-border">
                        <TableCell className="font-mono text-xs">{m.username}</td>
                        <TableCell className="text-sm">{m.role}</td>
                        <TableCell className="font-mono text-xs">{m.cpuCores}</td>
                        <TableCell className="font-mono text-xs">{m.ramGB}</td>
                        <TableCell className="font-mono text-xs">{m.gpuMemoryGB}</td>
                        <TableCell className="font-mono text-xs">{m.networkMbps}</td>
                        <TableCell className="font-mono text-xs">{m.currentTasks}/{m.maxTasks}</td>
                        <TableCell className="text-xs">
                          <Badge variant={m.isOnline ? "default" : "secondary"}>
                            {m.status}
                          </Badge>
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </div>
            </Card>
          </TabsContent>

          <TabsContent value="modes" className="mt-6">
            <Card>
              <CardHeader>
                <CardTitle>Operation Mode</CardTitle>
                <CardDescription>Set the global operation mode for the entire team</CardDescription>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                  {[
                    { id: "slow", name: "Slow (Quiet/Stealth)", desc: "Max stealth, minimal detection risk" },
                    { id: "medium", name: "Medium (Quick/Careful)", desc: "Balanced speed and stealth" },
                    { id: "fast", name: "Fast (Visible/Efficient)", desc: "Rapid execution, higher detection risk" },
                    { id: "aggressive", name: "Aggressive (Visible/Obvious)", desc: "Maximum speed, full visibility" }
                  ].map((m: any) => (
                    <Card key={m.id} className={`cursor-pointer p-4 border rounded-lg ${mode === m.id ? "border-primary bg-muted/50" : "border-transparent hover:border-muted/50"}`} onClick={() => handleModeChange(m.id)}>
                      <div className="flex items-start gap-3">
                        <div className="w-8 h-8 rounded-lg flex items-center justify-center {mode === m.id ? "bg-primary text-primary-foreground" : "bg-muted text-muted-foreground"}">
                          {mode === m.id ? <Check className="w-4 h-4" /> : <Circle className="w-3 h-3" />}
                        </div>
                        <div>
                          <div className="font-medium">{m.name}</td>
                          <div className="text-xs text-muted-foreground">{m.desc}</td>
                        </div>
                      </div>
                    </Card>
                  ))}
                </div>
                <div className="flex flex-col gap-2">
                  <div className="flex items-center gap-2">
                    <Label>Beacon Interval</Label>
                    <span className="font-mono text-sm">{mode === "slow" ? "3600s" : mode === "fast" ? "120s" : mode === "aggressive" ? "30s" : "600s"}</td>
                  </div>
                  <Slider value={mode === "slow" ? 3600 : mode === "fast" ? 120 : mode === "aggressive" ? 30 : 600} min={30} max={3600} step={30} />
                </div>
              </CardContent>
            </Card>
          </TabsContent>

          <TabsContent value="evasive" className="mt-6">
            <Card>
              <CardHeader>
                <CardTitle>Evasive Maneuvers</CardTitle>
                <CardDescription>Configure automatic evasive maneuvers for network threats</CardDescription>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="flex items-center justify-between p-3 border rounded-lg">
                  <div>
                    <Label>Enable Evasive Maneuvers</Label>
                    <p className="text-xs text-muted-foreground">Auto-trigger identity changes on network threats</p>
                  </div>
                  <Switch defaultChecked />
                </div>
                <div className="flex items-center justify-between p-3 border rounded-lg">
                  <div>
                    <Label>Auto Identity Change</Label>
                    <p className="text-xs text-muted-foreground">Automatically change identities when threats detected</p>
                  </div>
                  <Switch defaultChecked />
                </div>
                <div className="flex items-center justify-between p-3 border rounded-lg">
                  <div>
                    <Label>Auto Proxy Rotation</Label>
                    <p className="text-xs text-muted-foreground">Automatically rotate proxy chains</p>
                  </div>
                  <Switch defaultChecked />
                </div>
                <div className="flex items-center justify-between p-3 border rounded-lg">
                  <div>
                    <Label>MAC Rotation</Label>
                    <p className="text-xs text-muted-foreground">Automatically rotate MAC addresses</p>
                  </div>
                  <Switch defaultChecked />
                </div>
                <Button variant="outline" className="w-full">
                  Trigger Manual Evasive Maneuver
                </Button>
              </CardContent>
            </Card>
          </TabsContent>
        </Tabs>
      </div>
    </div>
  );
}
