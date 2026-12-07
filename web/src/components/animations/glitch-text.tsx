"use client";

import * as React from "react";
import { cn } from "@/lib/utils";

export interface GlitchTextProps extends React.ComponentProps<"h1"> {
  text: string;
  glitchSpeed?: number;
  color?: string;
}

export const GlitchText: React.FC<GlitchTextProps> = ({
  text,
  glitchSpeed = 500,
  color,
  className,
  ...props
}) => {
  const glitchChars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*()";

  const [glitchText, setGlitchText] = React.useState(text);

  React.useEffect(() => {
    const interval = setInterval(() => {
      if (Math.random() > 0.9) {
        const chars = text.split("").map((char, index) => {
          if (Math.random() > 0.9) {
            return glitchChars[Math.floor(Math.random() * glitchChars.length)];
          }
          return char;
        });
        setGlitchText(chars.join(""));
      } else {
        setGlitchText(text);
      }
    }, glitchSpeed);

    return () => clearInterval(interval);
  }, [text, glitchSpeed]);

  return (
    <h1
      className={cn("font-bold", className)}
      style={{ color }}
    >
      {glitchText}
    </h1>
  );
}
