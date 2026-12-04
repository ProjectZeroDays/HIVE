"use client";

import { useEffect, useState } from "react";

import { useRouter } from "next/navigation";

import { KeyRound } from "lucide-react";

import { AuthError, AuthLink, AuthShell, authInputClass } from "@/components/auth/auth-shell";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { api } from "@/lib/api";
import { auth } from "@/lib/auth";

export default function SetupPage() {
  const router = useRouter();
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [setupToken, setSetupToken] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const [checking, setChecking] = useState(true);
  const [unavailable, setUnavailable] = useState(false);
  const [completed, setCompleted] = useState(false);

  useEffect(() => {
    api
      .authStatus()
      .then(({ initialized }) => {
        if (initialized) router.replace("/login");
      })
      .catch((err) => {
        setError(err instanceof Error ? err.message : "Unable to connect to the backend service");
        setUnavailable(true);
      })
      .finally(() => setChecking(false));
  }, [router]);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (password !== confirm) {
      setError("The two passwords do not match");
      return;
    }
    if (password.length < 12) {
      setError("Password must be at least 12 characters");
      return;
    }
    setLoading(true);
    setError("");
    try {
      const { token } = await api.initPassword(password, setupToken.trim());
      auth.setToken(token);
      setCompleted(true);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Initialization failed");
    } finally {
      setLoading(false);
    }
  }

  return (
    <AuthShell
      title={completed ? "HIVE is ready" : unavailable ? "Setup unavailable" : "Set initial password"}
      description={
        completed
          ? "Your administrator password is configured. A passkey is optional and requires your authenticator."
          : unavailable
            ? "The backend or database is temporarily unavailable. Setup is closed to avoid overwriting an existing password."
            : "Enter the setup token from the server log, then choose a password of at least 12 characters."
      }
      footer={!completed && <AuthLink href="/login">Return to sign in</AuthLink>}
    >
      {checking ? (
        <p role="status" className="py-12 text-center text-slate-300">
          Checking initialization state…
        </p>
      ) : completed ? (
        <div className="space-y-3">
          <Button className="w-full" onClick={() => router.replace("/system/security?enroll=1")}>
            <KeyRound className="size-4" /> Set up a passkey (optional)
          </Button>
          <Button
            variant="outline"
            className="w-full border-white/25 bg-transparent text-slate-100 hover:bg-white/10 hover:text-white"
            onClick={() => router.replace("/function/tasks")}
          >
            Continue to HIVE
          </Button>
          <p className="text-center text-xs text-slate-400">
            Your password remains available even if you skip passkey enrollment.
          </p>
        </div>
      ) : unavailable ? (
        <div className="flex flex-col gap-4">
          <AuthError>{error}</AuthError>
          <Button type="button" className="w-full" onClick={() => window.location.reload()}>
            Retry
          </Button>
        </div>
      ) : (
        <form onSubmit={handleSubmit} className="flex flex-col gap-4">
          <div className="space-y-1.5">
            <Label htmlFor="setup-token" className="text-slate-200">
              Setup token
            </Label>
            <Input
              id="setup-token"
              value={setupToken}
              onChange={(e) => setSetupToken(e.target.value)}
              placeholder="Printed in the server log at startup"
              autoFocus
              autoComplete="off"
              className={authInputClass}
            />
          </div>
          <div className="space-y-1.5">
            <Label htmlFor="password" className="text-slate-200">
              New password
            </Label>
            <Input
              id="password"
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="At least 12 characters"
              autoComplete="new-password"
              className={authInputClass}
            />
          </div>
          <div className="space-y-1.5">
            <Label htmlFor="confirm" className="text-slate-200">
              Confirm password
            </Label>
            <Input
              id="confirm"
              type="password"
              value={confirm}
              onChange={(e) => setConfirm(e.target.value)}
              placeholder="Enter the password again"
              autoComplete="new-password"
              className={authInputClass}
            />
          </div>
          <AuthError>{error}</AuthError>
          <Button type="submit" className="w-full" disabled={loading || !setupToken.trim() || !password || !confirm}>
            {loading ? "Saving…" : "Set password and sign in"}
          </Button>
        </form>
      )}
    </AuthShell>
  );
}
