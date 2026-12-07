"use client";

import * as React from "react";
import { cn } from "@/lib/utils";

export interface ParticleRingProps extends React.ComponentProps<"div"> {
  particleCount?: number;
  size?: "sm" | "md" | "lg";
  color?: string;
}

export const ParticleRing: React.FC<ParticleRingProps> = ({
  particleCount = 12,
  size = "md",
  color,
  className,
  ...props
}) => {
  const sizes = {
    sm: "w-8 h-8",
    md: "w-12 h-12",
    lg: "w-16 h-16"
  };

  const particles = Array.from({ length: particleCount }, (_, i) => {
    const angle = (i / particleCount) * Math.PI * 2;
    return {
      id: i,
      x: Math.cos(angle) * 0.45,
      y: Math.sin(angle) * 0.45,
      delay: i * 0.1
    };
  });

  return (
    <div
      className={cn(
        "relative flex items-center justify-center",
        sizes[size],
        className
      )}
    >
      {particles.map((particle) => (
        <div
          key={particle.id}
          className="absolute w-1 h-1 rounded-full border-current opacity-50 animate-pulse"
          style={{
            transform: `translate(${particle.x * 100}%, ${particle.y * 100}%)`,
            animationDelay: `${particle.delay}s`
          }}
        />
      ))}
    </div>
  );
}
