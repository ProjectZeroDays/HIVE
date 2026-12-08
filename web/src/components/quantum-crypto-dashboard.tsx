"use client";

import * as React from "react";
import { Shield, Lock, RefreshCw, ArrowRight } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";

export default function QuantumCryptoDashboard() {
  return (
    <div className="space-y-6">
      <div className="flex flex-col lg:flex-row lg:items-start justify-between gap-4 border-b border-border pb-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Quantum-Resistant Cryptography</h1>
          <p className="text-muted-foreground">Post-quantum encryption, key exchange, and secure communications</p>
        </div>
        <div className="flex gap-2">
          <Button variant="default" size="sm">
            Generate Keys
          </Button>
          <Button variant="outline" size="sm">
            Rotate Keys
          </Button>
          <Button variant="outline" size="sm">
            Export Keys
          </Button>
        </div>
      </div>

      {/* Algorithm Status Cards */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Shield className="h-4 w-4" /> Kyber KEM
            </CardTitle>
            <CardDescription>Key Encapsulation Mechanism</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-3">
              <div className="flex justify-between text-sm text-muted-foreground">
                <span>Algorithm</span>
                <span className="font-mono">Kyber-512</span>
              </div>
              <div className="flex justify-between text-sm text-muted-foreground">
                <span>Security Level</span>
                <span className="text-green-600 font-medium">Level 1</span>
              </div>
              <div className="flex justify-between text-sm text-muted-foreground">
                <span>Public Key Size</span>
                <span className="font-mono">800 bytes</span>
              </div>
              <div className="flex justify-between text-sm text-muted-foreground">
                <span>Private Key Size</span>
                <span className="font-mono">1632 bytes</span>
              </div>
              <div className="flex justify-between text-sm text-muted-foreground">
                <span>Ciphertext Size</span>
                <span className="font-mono">768 bytes</span>
              </div>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Shield className="h-4 w-4" /> Dilithium
            </CardTitle>
            <CardDescription>Digital Signature Scheme</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-3">
              <div className="flex justify-between text-sm text-muted-foreground">
                <span>Algorithm</span>
                <span className="font-mono">Dilithium-2</span>
              </div>
              <div className="flex justify-between text-sm text-muted-foreground">
                <span>Security Level</span>
                <span className="text-green-600 font-medium">Level 2</span>
              </div>
              <div className="flex justify-between text-sm text-muted-foreground">
                <span>Public Key Size</span>
                <span className="font-mono">1312 bytes</span>
              </div>
              <div className="flex justify-between text-sm text-muted-foreground">
                <span>Private Key Size</span>
                <span className="font-mono">2528 bytes</span>
              </div>
              <div className="flex justify-between text-sm text-muted-foreground">
                <span>Signature Size</span>
                <span className="font-mono">2420 bytes</span>
              </div>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Shield className="h-4 w-4" /> SPHINCS+
            </CardTitle>
            <CardDescription>Stateless Hash-Based Signatures</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-3">
              <div className="flex justify-between text-sm text-muted-foreground">
                <span>Algorithm</span>
                <span className="font-mono">SPHINCS+-128s</span>
              </div>
              <div className="flex justify-between text-sm text-muted-foreground">
                <span>Security Level</span>
                <span className="text-green-600 font-medium">Level 1</span>
              </div>
              <div className="flex justify-between text-sm text-muted-foreground">
                <span>Public Key Size</span>
                <span className="font-mono">32 bytes</span>
              </div>
              <div className="flex justify-between text-sm text-muted-foreground">
                <span>Private Key Size</span>
                <span className="font-mono">64 bytes</span>
              </div>
              <div className="flex justify-between text-sm text-muted-foreground">
                <span>Signature Size</span>
                <span className="font-mono">7856 bytes</span>
              </div>
            </div>
          </CardContent>
        </Card>
      </div>

      {/* Hybrid Encryption Section */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Lock className="h-4 w-4" /> Hybrid Encryption
          </CardTitle>
          <CardDescription>Combine classical AES-256-GCM with post-quantum Kyber key encapsulation</CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex items-center gap-3">
            <Badge variant="secondary">Hybrid: Kyber + AES-256-GCM</Badge>
            <Badge variant="secondary">Quantum-Resistant</Badge>
            <Badge variant="secondary">Forward Secrecy</Badge>
          </div>
          <div className="bg-muted/50 p-4 rounded-lg text-sm font-mono">
            {`// Encrypt with hybrid encryption
const encrypted = await hybridEncryption.encrypt(
  plaintext,
  recipientPublicKey
);

// Decrypt with recipient's private key
const decrypted = await hybridEncryption.decrypt(
  encryptedMessage,
  recipientPrivateKey
);

// Verify digital signature
const verified = HybridEncryption.verifySignature(
  encryptedMessage.dilithiumSignature,
  encryptedMessage.encryptedData,
  senderPublicKey
);`}
          </div>
          <div className="flex gap-2">
            <Button variant="outline" size="sm">
              Generate Key Pair
            </Button>
            <Button variant="outline" size="sm">
              Test Encryption
            </Button>
            <Button variant="outline" size="sm">
              Test Decryption
            </Button>
          </div>
        </CardContent>
      </Card>

      {/* Quantum Key Exchange Section */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <RefreshCw className="h-4 w-4" /> Quantum Key Exchange
          </CardTitle>
          <CardDescription>Establish quantum-secure shared secrets between parties</CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex flex-col gap-4">
            <div className="grid grid-cols-3 gap-4">
              <Card className="p-4 border border-border rounded-lg">
                <div className="flex items-center gap-3">
                  <div className="w-8 h-8 rounded-lg bg-blue-100 flex items-center justify-center text-blue-600">
                    <RefreshCw className="h-4 w-4" />
                  </div>
                  <div>
                    <div className="font-medium">Initiator</div>
                    <div className="text-xs text-muted-foreground">Key Generator</div>
                  </div>
                </div>
              </Card>
              <div className="flex items-center justify-center py-4">
                <div className="flex flex-col items-center">
                  <span className="text-xs text-muted-foreground">Key Exchange</span>
                  <div className="mt-2 w-8 h-8 rounded-full bg-blue-100 flex items-center justify-center">
                    <RefreshCw className="h-4 w-4 text-blue-600 animate-spin" />
                  </div>
                </div>
                <div className="flex items-center gap-2">
                  <ArrowRight className="h-4 w-4 text-muted-foreground" />
                </div>
                <div className="flex flex-col items-center">
                  <span className="text-xs text-muted-foreground">Responder</span>
                  <div className="mt-2 w-8 h-8 rounded-full bg-green-100 flex items-center justify-center text-green-600">
                    <Shield className="h-4 w-4" />
                  </div>
                </div>
              </div>
              <div className="flex items-center gap-3">
                <div className="w-8 h-8 rounded-lg bg-green-100 flex items-center justify-center text-green-600">
                  <Shield className="h-4 w-4" />
                </div>
                <div>
                  <div className="font-medium">Responder</div>
                  <div className="text-xs text-muted-foreground">Shared Secret</div>
                </div>
              </div>
            </div>
          </div>
          <div className="flex gap-2">
            <Button variant="outline" size="sm" disabled>
              Initiate Exchange
            </Button>
            <Button variant="outline" size="sm" disabled>
              Respond to Exchange
            </Button>
            <Button variant="outline" size="sm" disabled>
              Complete Exchange
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
