"use client";

import { useEffect, useState } from "react";

import { cn } from "@/lib/cn";

/** Hitung mundur; selisih jam klien-server dikoreksi lewat serverTime. */
export function Timer({
  expiresAt,
  serverTime,
  onExpire,
}: {
  expiresAt: string;
  serverTime: string;
  onExpire: () => void;
}) {
  const [left, setLeft] = useState<number | null>(null);

  useEffect(() => {
    const deadline = Date.now() + Date.parse(expiresAt) - Date.parse(serverTime);
    let fired = false;
    function tick() {
      const seconds = Math.max(0, Math.ceil((deadline - Date.now()) / 1000));
      setLeft(seconds);
      if (seconds === 0 && !fired) {
        fired = true;
        onExpire();
      }
    }
    const first = setTimeout(tick, 0);
    const every = setInterval(tick, 500);
    return () => {
      clearTimeout(first);
      clearInterval(every);
    };
  }, [expiresAt, serverTime, onExpire]);

  if (left === null) return null;
  return (
    <p role="timer" className={cn("text-xl font-bold tabular-nums", left < 60 && "text-danger")}>
      {Math.floor(left / 60)}:{String(left % 60).padStart(2, "0")}
    </p>
  );
}
