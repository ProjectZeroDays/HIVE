"use client";

import * as React from "react";
import { cn } from "@/lib/utils";

export interface PulseRingProps extends React.ComponentProps<"div"> {
  size?: "sm" | "md" | "lg";
  color?: string;
  active?: boolean;
}

export const PulseRing: React.FC<PulseRingProps> = ({
  size = "md",
  color,
  active = true,
  className,
  ...props
}) => {
  const sizes = {
    sm: "w-4 h-4",
    md: "w-6 h-6",
    lg: "w-8 h-8"
  };

  return (
    <div
      className={cn(
        "relative flex items-center justify-center",
        sizes[size],
        active ? "animate-pulse" : "",
        className
      )}
      style={{ color }}
    >
      <div className="absolute inset-0 border-current rounded-full opacity-50" />
      <div className="absolute inset-0 border-current rounded-full border-opacity-25 animate-pulse" />
    </div>
  );
}
