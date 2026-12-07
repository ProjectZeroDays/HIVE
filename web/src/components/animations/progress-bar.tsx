"use client";

import * as React from "react";
import { cn } from "@/lib/utils";

export interface ProgressBarProps extends React.ComponentProps<"div"> {
  value: number;
  max?: number;
  variant?: "default" | "success" | "warning" | "destructive" | "info";
  showLabel?: boolean;
  size?: "sm" | "md" | "lg";
}

export const ProgressBar: React.FC<ProgressBarProps> = ({
  value,
  max = 100,
  variant = "default",
  showLabel = false,
  size = "md",
  className,
  ...props
}) => {
  const percentage = Math.min(100, Math.max(0, (value / max) * 100));

  const variants = {
    default: "bg-primary",
    success: "bg-green-500",
    warning: "bg-yellow-500",
    destructive: "bg-red-500",
    info: "bg-blue-500"
  };

  const sizes = {
    sm: "h-1",
    md: "h-2",
    lg: "h-4"
  };

  return (
    <div className={cn("w-full", sizes[size], className)}>
      <div className="relative flex overflow-hidden rounded-full border">
        <div
          className={cn("absolute left-0 top-0 h-full transition-all duration-300 ease-out", variants[variant])}
          style={{ width: `${percentage}%` }}
        />
        {showLabel && (
          <div className="absolute inset-0 flex items-center justify-center text-xs font-medium text-white">
            {Math.round(percentage)}%
          </div>
        )}
      </div>
    </div>
  );
}
