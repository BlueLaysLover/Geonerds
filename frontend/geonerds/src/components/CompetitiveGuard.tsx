"use client";

import { useEffect } from "react";
import { useRouter, usePathname } from "next/navigation";
import { useWebSocket } from "@/context/WebSocketContext";

/**
 * Global component that forces the user back to /competitive
 * if they are in an active competitive game and navigate elsewhere.
 * Mounted in the root layout so it runs on every page.
 */
export default function CompetitiveGuard() {
  const router = useRouter();
  const pathname = usePathname();
  const { competitiveLocked } = useWebSocket();

  useEffect(() => {
    if (competitiveLocked && pathname !== "/competitive") {
      router.replace("/competitive");
    }
  }, [competitiveLocked, pathname, router]);

  return null;
}
