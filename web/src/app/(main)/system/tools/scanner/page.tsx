"use client";

import * as React from "react";

import { Search, Target, Wifi, Laptop, Phone, Desktop, Server, RefreshCw } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Separator } from "@/components/ui/separator";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Badge } from "@/components/ui/badge";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { api } from "@/lib/api";

type ScanTargetType = "ip" | "domain" | "mac" | "email" | "phone" | "username" | "url";
type DeviceType = "camera" | "tv" | "mobile" | "iot" | "desktop" | "laptop" | "server" | "router" | "printer" | "nas" | "smart-tv" | "game-console" | "medical-device" | "industrial-control" | "unknown";

interface ScanTarget {
  id: string;
  type: ScanTargetType;
  target: string;
  port?: string;
  categories: DeviceType[];
}

interface ScanResult {
  target: string;
  deviceType: DeviceType;
  openPorts: number[];
  services: Array<{ port: number; service: string; version?: string }>;
  vulnerabilities: Array<{ name: string; severity: string; description: string }>;
}

const DEVICE_TYPES: { id: DeviceType; label: string }[] = [
  { id: "camera", label: "Security Camera" },
  { id: "tv", label: "Smart TV" },
  { id: "mobile", label: "Mobile Phone" },
  { id: "iot", label: "IoT Device" },
  { id: "desktop", label: "Desktop Computer" },
  { id: "laptop", label: "Laptop Computer" },
  { id: "server", label: "Server" },
  { id: "router", label: "Router" },
  { id: "printer", label: "Printer" },
  { id: "nas", label: "NAS Device" },
  { id: "smart-tv", label: "Smart TV" },
  { id: "game-console", label: "Game Console" },
  { id: "medical-device", label: "Medical Device" },
  { id: "industrial-control", label: "Industrial Control" },
];

const DEFAULT_TARGET_TYPES: ScanTargetType[] = ["ip", "domain", "mac", "email", "phone", "username", "url"];

export default function NetworkScannerPage() {
  const [target, setTarget] = React.useState("");
  const [targetType, setTargetType] = useState<ScanTargetType>("ip");
  const [deviceTypes, setDeviceTypes] = React.useState<DeviceType[]>([]);
  const [scanResults, setScanResults] = React.useState<ScanResult[]>([]);
  const [scanning, setScanning] = React.useState(false);
  const [activeTab, setActiveTab] = React.useState("scanner");

  const handleScan = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!target.trim()) return;

    setScanning(true);

    try {
      const response = await fetch("http://localhost:4096/api/scanner/scan", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          target,
          targetType,
          deviceTypes,
          scanType: "deep",
        }),
      });

      const data = await response.json();
      setResults(data.results || []);
    } catch (error) {
      console.error("Scan failed:", error);
    } finally {
      setScanning(false);
    }
  };

  const handleAddTarget = () => {
    if (!target.trim()) return;
    setTarget("");
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4 border-b border-border pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Network Scanner</h1>
          <p className="text-muted-foreground">
            Scan networks for devices, services, and vulnerabilities. Supports IP, domain, MAC, email, phone, username, and URL targets.
          </p>
        </div>
        <Badge variant="secondary">Network Scanner</Badge>
      </div>

      <Tabs defaultValue="scanner" className="w-full">
        <TabsList className="[&_[role=tab]]:border-b-[2px]">
          <TabsTrigger value="scanner">Network Scanner</TabsTrigger>
          <TabsTrigger value="targets">Target Management</TabsTrigger>
          <TabsTrigger value="results">Scan Results</TabsTrigger>
        </TabsList>

        <TabsContent value="scanner" className="mt-6">
          <Card>
            <CardHeader>
              <CardTitle>Network Scanner</CardTitle>
              <CardDescription>Scan targets for open ports, services, and vulnerabilities</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <form onSubmit={handleScan} className="space-y-4 max-w-2xl">
                <div className="flex flex-col gap-2">
                  <Label htmlFor="target">Target</Label>
                  <div className="flex gap-2">
                    <Input
                      id="target"
                      placeholder="192.168.1.0/24, example.com, or username"
                      value={target}
                      onChange={(e) => setTarget(e.target.value)}
                      disabled={scanning}
                    />
                    <Button type="submit" disabled={loading || !target} className="w-full">
                      {scanning ? "Scanning..." : "Start Scan"}
                    </Button>
                  </div>
                </div>
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <div className="flex flex-col gap-2">
                    <Label htmlFor="targetType">Target Type</Label>
                      <select
                        className="border border-input bg-background rounded-md px-3 py-2 text-sm"
                        value={targetType}
                        onChange={(e) => setTargetType(e.target.value as ScanTargetType)}
                      >
                        {DEFAULT_TARGET_TYPES.map((t) => (
                          <option key={t} value={t}>
                            {t.charAt(0).toUpperCase() + t.slice(1)}
                          </option>
                        ))}
                      </select>
                    </div>
                    <div className="flex flex-col gap-2">
                      <Label htmlFor="deviceTypes">Device Types</Label>
                      <div className="flex flex-wrap gap-2">
                        {DEVICE_TYPES.map((dt) => (
                          <label key={dt.id} className="flex items-center gap-2 cursor-pointer p-2 rounded hover:bg-muted/50">
                            <input
                              type="checkbox"
                              checked={deviceTypes.includes(dt.id)}
                              onChange={() => {
                                setDeviceTypes(prev =>
                                  prev.includes(dt.id)
                                    ? prev.filter((t) => t !== dt.id)
                                    : [...prev, dt.id]
                                )}
                            />
                            <span>{dt.label}</span>
                          </label>
                        ))}
                      </div>
                    </div>
                  </div>
                  <Button type="submit" disabled={loading || !target} className="w-full">
                    {scanning ? "Scanning..." : "Start Network Scan"}
                  </Button>
                </div>
              </form>
            </CardContent>
          </Card>

          {scanResults.length > 0 && (
            <Card>
              <CardHeader>
                <CardTitle>Scan Results ({results.length} devices found)</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="overflow-x-auto">
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHeaderCell>Target</TableHeaderCell>
                        <TableHeaderCell>Type</TableHeaderCell>
                        <TableHeaderCell>Open Ports</TableHeaderCell>
                        <TableHeaderCell>Services</TableHeaderCell>
                        <TableHeaderCell>Vulnerabilities</TableHeaderCell>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {scanResults.map((r, i) => (
                        <TableRow key={i} className="border-b border-border">
                          <TableCell className="font-mono text-xs">{r.target}</td>
                          <TableCell className="text-xs capitalize">{r.deviceType}</td>
                          <TableCell className="font-mono text-xs">{r.openPorts.join(", ") || "none"}</td>
                          <TableCell className="text-sm">
                            {r.services.map((s) => `${s.service} (${s.port})`).join(", ") || "none"}
                          </TableCell>
                          <TableCell className="text-xs">
                            <Badge variant={r.vulnerabilities.some((v) => v.severity === "critical") ? "destructive" : r.vulnerabilities.some((v) => v.severity === "high") ? "warning" : "secondary"}>
                              {r.vulnerabilities.length} findings
                            </Badge>
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </div>
              </CardContent>
            </Card>
          )}
        </TabsContent>

        <TabsContent value="targets" className="mt-6">
          <Card>
            <CardHeader>
              <CardTitle>Target Management</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="space-y-4">
                <div className="flex items-center gap-2">
                  <Input
                    placeholder="Add target (IP, domain, email, etc.)"
                    className="flex-1"
                  />
                  <Button onClick={handleAddTarget}>Add Target</Button>
                </div>
                <div className="overflow-x-auto">
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHeaderCell>Target</TableHeaderCell>
                        <TableHeaderCell>Type</TableHeaderCell>
                        <TableHeaderCell>Categories</TableHeaderCell>
                        <TableHeaderCell>Actions</TableHeaderCell>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {/* Target list would go here */}
                    </TableBody>
                  </Table>
                </div>
              </div>
            </Card>
          </TabsContent>

          <TabsContent value="results" className="mt-6">
            <Card>
              <CardHeader>
                <CardTitle>Scan History</CardTitle>
              </CardHeader>
              <CardContent>
                <p className="text-muted-foreground">Scan results will appear here after running a scan.</p>
              </CardContent>
            </Card>
          </TabsContent>
        </Tabs>
      </div>
    </div>
  );
}
