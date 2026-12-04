"use client";

import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { DownloadIcon } from "lucide-react";

type Platform = "android" | "ios" | "windows" | "macos" | "linux" | "unknown";

function detectPlatform(): Platform {
  const ua = navigator.userAgent.toLowerCase();
  if (/android/.test(ua)) return "android";
  if (/iphone|ipad|ipod/.test(ua)) return "ios";
  if (/windows/.test(ua)) return "windows";
  if (/macintosh|mac os x/.test(ua)) return "macos";
  if (/linux/.test(ua)) return "linux";
  return "unknown";
}

export function PWAInstallToast() {
  const [showInstall, setShowInstall] = useState(false);
  const [isPWA, setIsPWA] = useState(false);
  const [platform, setPlatform] = useState<Platform>("unknown");
  const deferredPromptRef = useRef<any>(null);

  useEffect(() => {
    setPlatform(detectPlatform());

    if ("serviceWorker" in navigator) {
      navigator.serviceWorker
        .register("/sw.js")
        .catch((registrationError) => {
          console.log("SW registration failed: ", registrationError);
        });
    }

    // Detect if already running as PWA
    const isStandalone = window.matchMedia("(display-mode: standalone)").matches;
    const isInStandaloneMode = (window.navigator as any).standalone === true;
    setIsPWA(isStandalone || isInStandaloneMode);

    // Listen for beforeinstallprompt event (Chrome/Edge on Android, Windows, macOS, Linux)
    const handleBeforeInstallPrompt = (e: Event) => {
      e.preventDefault();
      deferredPromptRef.current = e;
      if (!isStandalone && !isInStandaloneMode) {
        setShowInstall(true);
      }
    };

    window.addEventListener("beforeinstallprompt", handleBeforeInstallPrompt);

    // Listen for app installed event
    const handleAppInstalled = () => {
      deferredPromptRef.current = null;
      setShowInstall(false);
      setIsPWA(true);
    };

    window.addEventListener("appinstalled", handleAppInstalled);

    return () => {
      window.removeEventListener("beforeinstallprompt", handleBeforeInstallPrompt);
      window.removeEventListener("appinstalled", handleAppInstalled);
    };
  }, []);

  const handleInstall = async () => {
    if (deferredPromptRef.current) {
      deferredPromptRef.current.prompt();
      const choiceResult = await deferredPromptRef.current.userChoice;
      if (choiceResult.outcome === "accepted") {
        setShowInstall(false);
        setIsPWA(true);
      }
      deferredPromptRef.current = null;
    } else if (isPWA) {
      setShowInstall(false);
    }
  };

  const handleDismiss = () => {
    setShowInstall(false);
  };

  if (isPWA || !showInstall) {
    return null;
  }

  // Platform-specific install hint
  const platformHint = (() => {
    switch (platform) {
      case "android":
        return (
          <>
            Open this page in <b>Chrome</b>, tap the menu <b>⋮</b> → <b>Add to Home screen</b>,
            or use the button below.
          </>
        );
      case "ios":
        return (
          <>
            Open this page in <b>Safari</b>, tap the <b>share</b> icon → <b>Add to Home Screen</b>.
          </>
        );
      case "windows":
      case "macos":
      case "linux":
        return (
          <>
            Install HIVE on your desktop from your browser's address bar (install icon) or use the
            button below. Desktop executables are also available on the Releases page.
          </>
        );
      default:
        return <span>Install HIVE as a Progressive Web App.</span>;
    }
  })();

  return (
    <div
      className="fixed top-0 left-0 right-0 z-50 px-4 py-2.5 bg-primary/90 backdrop-blur-md border-b border-primary/30"
    >
      <div className="max-w-6xl mx-auto flex flex-row items-center justify-between gap-3">
        <div className="flex flex-col sm:flex-row sm:items-center gap-2 text-primary-foreground text-sm font-medium">
          <div className="flex items-center justify-center w-5 h-5 rounded-full bg-primary-foreground text-primary">
            <DownloadIcon className="size-4" />
          </div>
          <span>Install HIVE as a Progressive Web App</span>
        </div>
        <div className="flex flex-col sm:flex-row items-end gap-2 w-full sm:w-auto">
          <div className="flex flex-col sm:flex-row items-start gap-1 text-xs text-primary-foreground/90 leading-relaxed">
            {platformHint}
          </div>
          <div className="flex items-center gap-2">
            <Button
              size="sm"
              variant="outline"
              className="bg-primary-foreground text-primary px-3 py-1.5 text-sm font-medium"
              onClick={handleInstall}
            >
              Download App
            </Button>
            <Button
              size="sm"
              variant="ghost"
              className="text-primary-foreground px-2 py-1.5 text-sm"
              onClick={handleDismiss}
            >
              Not now
            </Button>
          </div>
        </div>
      </div>
    </div>
  );
}
