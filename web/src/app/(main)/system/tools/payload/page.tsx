"use client";

import * as React from "react";

import { Upload, ShieldAlert, Play, Download, RefreshCw } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Separator } from "@/components/ui/separator";
import { Switch } from "@/components/ui/switch";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Textarea } from "@/components/ui/textarea";
import { api } from "@/lib/api";

export default function PayloadPage() {
  const [payloadData, setPayloadData] = React.useState("");
  const [encoder, setEncoder] = React.useState("polymorphic");
  const [key, setKey] = React.useState("");
  const [encoded, setEncoded] = React.useState("");
  const [loading, setLoading] = React.useState(false);
  const [deliveries, setDeliveries] = React.useState<any[]>([]);

  const handleEncode = async () => {
    setLoading(true);
    try {
      const resp = await api.post("/api/skills/polymorphic-payload/encode", {
        data: payloadData,
        encoder,
        key
      });
      setEncoded(resp.data.encoded || "");
    } catch (err) {
      console.error("Failed to encode", err);
    } finally {
      setLoading(false);
    }
  };

  const handleDeliver = async () => {
    try {
      const resp = await api.post("/api/skills/payload-delivery/deliver", {
        payload: encoded,
        target: "target.example.com"
      });
      setDeliveries([resp.data, ...deliveries]);
    } catch (err) {
      console.error("Failed to deliver", err);
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4 border-b border-border pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Payload Delivery</h1>
          <p className="text-muted-foreground">
            Automated payload delivery with polymorphic encoding
          </p>
        </div>
        <Badge variant="default">Payload Management</Badge>
      </div>

      <Tabs defaultValue="encode" className="w-full">
        <TabsList className="[&_[role=tab]]:border-b-[2px]">
          <TabsTrigger value="encode">Encode Payload</TabsTrigger>
          <TabsTrigger value="deliver">Deliver Payload</TabsTrigger>
          <TabsTrigger value="history">Delivery History</TabsTrigger>
        </TabsList>

        <TabsContent value="encode" className="mt-6">
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <Upload className="h-4 w-4" /> Payload Input
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="flex flex-col gap-2">
                  <Label>Payload Data</Label>
                  <Textarea
                    className="h-80 font-mono text-sm"
                    value={payloadData}
                    onChange={(e) => setPayloadData(e.target.value)}
                    placeholder="Payload shellcode or script content..."
                  />
                </div>
                <div className="grid grid-cols-2 gap-4">
                  <div className="flex flex-col gap-2">
                    <Label>Encoder</Label>
                    <select className="border border-input bg-background rounded-md px-3 py-2 text-sm" value={encoder} onChange={(e) => setEncoder(e.target.value)}>
                      <option value="polymorphic">Polymorphic</option>
                      <option value="aes">AES-256</option>
                      <option value="xor">XOR</option>
                      <option value="base64">Base64</option>
                      <option value="none">None</option>
                    </select>
                  </div>
                  <div className="flex flex-col gap-2">
                    <Label>Encryption Key (optional)</Label>
                    <input className="border border-input bg-background rounded-md px-3 py-2 text-sm" value={key} onChange={(e) => setKey(e.target.value)} />
                  </div>
                </div>
                <Button onClick={handleEncode} disabled={loading} className="w-full">
                  {loading ? "Encoding..." : "Encode Payload"}
                </Button>
              </CardContent>
            </Card>
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <ShieldAlert className="h-4 w-4" /> Encoded Output
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <Textarea
                  className="h-[400px] font-mono text-xs text-muted-foreground bg-muted"
                  value={encoded}
                  readOnly
                />
                <Button
                  onClick={() => {
                    if (encoded) {
                      navigator.clipboard.writeText(encoded);
                    }
                  }}
                  className="w-full"
                >
                  Copy Encoded Payload
                </Button>
              </CardContent>
            </Card>
          </div>
        </TabsContent>

        <TabsContent value="deliver" className="mt-6">
          <Card>
            <CardHeader>
              <CardTitle>Deliver Payload</CardTitle>
              <CardDescription>Deliver the encoded payload to a target</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="flex flex-col gap-4">
                <div className="flex items-center justify-between p-3 border rounded-lg">
                  <div>
                    <Label>Payload</Label>
                    <p className="text-xs text-muted-foreground">{encoded.substring(0, 50)}...</p>
                  </div>
                  <Button size="sm">Use Encoded Payload</Button>
                </div>
                <div className="flex flex-col gap-2">
                  <Label>Target</Label>
                  <input className="border border-input bg-background rounded-md px-3 py-2 text-sm" placeholder="target.example.com" />
                </div>
                <div className="flex flex-col gap-2">
                  <Label>Delivery Method</Label>
                  <select className="border border-input bg-background rounded-md px-3 py-2 text-sm">
                    <option>HTTP</option>
                    <option>HTTPS</option>
                    <option>DNS</option>
                    <option>SMTP</option>
                    <option>SMB</option>
                    <option>Email</option>
                  </select>
                </div>
                <Button onClick={handleDeliver} className="w-full">
                  Deliver Payload
                </Button>
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="history" className="mt-6">
          <Card>
            <CardHeader>
              <CardTitle>Delivery History</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead>
                    <tr>
                      <th className="text-left pb-2">ID</th>
                      <th className="text-left pb-2">Target</th>
                      <th className="text-left pb-2">Method</th>
                      <th className="text-left pb-2">Status</th>
                      <th className="text-left pb-2">Time</th>
                    </tr>
                  </thead>
                  <tbody>
                    {deliveries.map((d, i) => (
                      <tr key={i} className="border-b border-border">
                        <td className="py-2 font-mono text-xs">{d.id?.slice(0, 8) || "—"}</td>
                        <td className="py-2">{d.target || "—"}</td>
                        <td className="py-2">{d.method || "—"}</td>
                        <td className="py-2">
                          <Badge variant={d.status === "delivered" ? "default" : "secondary"}>
                            {d.status}
                          </Badge>
                        </td>
                        <td className="py-2 text-muted-foreground">{d.timestamp || "—"}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  );
}
