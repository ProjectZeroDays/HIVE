"use client";

import * as React from "react";
import { cn } from "@/lib/utils";

export interface SpinnerProps extends React.ComponentProps<"div"> {
  size?: "sm" | "md" | "lg";
  variant?: "default" | "glow" | "pulse";
  color?: string;
}

export const Spinner: React.FC<SpinnerProps> = ({
  className,
  size = "md",
  variant = "default",
  color,
  ...props
}) => {
  const sizes = {
    sm: "w-4 h-4",
    md: "w-6 h-6",
    lg: "w-8 h-8"
  };

  const variants = {
    default: "animate-spin",
    glow: "animate-spin glow",
    pulse: "animate-spin pulse-glow"
  };

  return (
    <div
      className={cn(
        "relative flex items-center justify-center",
        sizes[size],
        variants[variant],
        className
      )}
      style={{ color }}
    >
      <div className="absolute inset-0 border-current rounded-full opacity-25 animate-spin" />
      <div className="absolute inset-0 border-current rounded-full border-opacity-50 animate-spin" />
      <div className="absolute inset-0 border-current rounded-full" />
    </div>
  );
}
