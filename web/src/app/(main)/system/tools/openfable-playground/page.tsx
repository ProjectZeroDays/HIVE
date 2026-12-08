"use client";

import * as React from "react";

import { Terminal, Monitor, Shield, Zap, Brain, Bot, Zap as ZapIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Separator } from "@/components/ui/separator";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Badge } from "@/components/ui/badge";
import { Switch } from "@/components/ui/switch";
import { api } from "@/lib/api";

export default function OpenFablePage() {
  const [sessionId, setSessionId] = React.useState<string | null>(null);
  const [isConnected, setIsConnected] = React.useState(false);
  const [messages, setMessages] = React.useState<any[]>([]);
  const [inputValue, setInputValue] = React.useState("");
  const [isSending, setIsSending] = React.useState(false);
  const [sessionIdError, setSessionIdError] = React.useState("");

  const handleCreateSession = async () => {
    try {
      const resp = await api.post("/api/openfable/sessions");
      setSessionId(resp.data.session_id);
      setIsConnected(true);
    } catch (err) {
      console.error("Failed to create session", err);
    }
  };

  const handleSend = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!inputValue.trim() || !sessionId) return;
    setIsSending(true);
    try {
      await api.post(`/api/openfable/sessions/${sessionId}/message`, {
        message: inputValue,
      });
      setInputValue("");
    } catch (err) {
      console.error("Failed to send message", err);
    } finally {
      setIsSending(false);
    }
  };

  return (
    <div className="flex flex-col h-full">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4 border-b border-border pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">OpenFable Terminal</h1>
          <p className="text-muted-foreground">Terminal-native AI coding agent with persistent memory</p>
        </div>
        <div className="flex items-center gap-4">
          <Badge variant={isConnected ? "default" : "secondary"}>
            {isConnected ? "Connected" : "Disconnected"}
          </Badge>
          <Badge variant={!sessionId ? "destructive" : "default"}>
            {sessionId || "No session"}
          </Badge>
        </div>
      </div>

      <div className="flex-1 flex flex-col h-[calc(100vh-4rem)]">
        <Tabs defaultValue="chat" className="w-full h-full">
          <TabsList className="[&_[role=tab]]:border-b-[2px]">
            <TabsTrigger value="chat">Chat</TabsTrigger>
            <TabsTrigger value="settings">Settings</TabsTrigger>
          </TabsList>

          <TabsContent value="chat" className="h-full flex flex-col">
            <div className="flex-1 overflow-y-auto border-b border-border p-4">
              <div className="flex flex-col gap-4">
                {messages.map((msg) => (
                  <div key={msg.id} className={`flex flex-col gap-2 ${msg.role === "user" ? "ml-auto" : ""}`}>
                    <div className={msg.role === "user" ? "text-left" : "text-right"}>
                      <div className={`inline-block max-w-[80%] rounded-lg p-3 ${msg.role === "user" ? "bg-primary text-white" : "bg-muted text-muted-foreground"}`}>
                        {msg.content}
                      </div>
                    </div>
                  </div>
                ))}
              </div>
              <div className="flex flex-col gap-2 mt-4 border-t border-border pt-4">
                <div className="relative flex flex-col w-full">
                  <textarea
                    className="w-full min-h-[80px] max-h-[200px] rounded-lg border border-input bg-background p-3 text-sm focus:ring-2 focus:ring-primary resize-none"
                    value={inputValue}
                    onChange={(e) => setInputValue(e.target.value)}
                    onKeyDown={(e) => {
                      if (e.key === "Enter" && !e.shiftKey) {
                        e.preventDefault();
                        handleSend(e);
                      }
                    }}
                  />
                  <div className="absolute bottom-0 right-0 mt-2 gap-2 px-2">
                    <Button size="sm" disabled={!sessionId || isSending || !inputValue.trim()} onClick={handleSend}>
                      Send
                    </Button>
                  </div>
                </div>
              </div>
            </div>
          </TabsContent>

          <TabsContent value="settings" className="mt-6">
            <Card>
              <CardHeader>
                <CardTitle>Configuration</CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="flex items-center gap-2">
                  <Label htmlFor="model">Model</Label>
                  <select className="border border-input bg-background rounded-md px-3 py-2 text-sm" defaultValue="openrouter">
                    <option value="openrouter">OpenRouter (Moimo Auto)</option>
                    <option value="moonshot">Moonshot</option>
                    <option value="anthropic">Anthropic Claude</option>
                    <option value="openai">OpenAI GPT</option>
                  </select>
                </div>
                <div className="flex items-center gap-2">
                  <Label>Enable OBLITERATUS Abliteration</Label>
                  <Switch checked={true} />
                </div>
                <div className="flex items-center gap-2">
                  <Label>Context Window</Label>
                  <input type="number" value={100000} className="border border-input bg-background rounded-md px-3 py-2 text-sm w-24" disabled />
                </div>
              </CardContent>
            </Card>
          </TabsContent>
        </Tabs>
      </div>
    </div>
  );
}
