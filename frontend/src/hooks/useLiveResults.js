import { useEffect, useRef, useState } from "react";
import { wsUrl } from "../api/client";

// Keeps a live vote-count map for a poll, pushed over WebSocket.
// Falls back to the initial snapshot passed in until the socket delivers an update.
export function useLiveResults(pollId, initialCounts) {
  const [counts, setCounts] = useState(initialCounts || {});
  const [connected, setConnected] = useState(false);
  const retryRef = useRef(0);
  const gotLiveUpdate = useRef(false);

  // Seed from the initial snapshot once it arrives (async fetch resolves
  // after first render), but never let a stale snapshot clobber a value
  // already pushed live over the socket.
  useEffect(() => {
    if (initialCounts && !gotLiveUpdate.current) {
      setCounts(initialCounts);
    }
  }, [initialCounts]);

  useEffect(() => {
    if (!pollId) return;
    let socket;
    let closedByEffect = false;
    let retryTimer;

    function connect() {
      socket = new WebSocket(wsUrl(pollId));

      socket.onopen = () => {
        retryRef.current = 0;
        setConnected(true);
      };

      socket.onmessage = (event) => {
        try {
          gotLiveUpdate.current = true;
          setCounts(JSON.parse(event.data));
        } catch {
          // ignore malformed frame
        }
      };

      socket.onclose = () => {
        setConnected(false);
        if (closedByEffect) return;
        const delay = Math.min(1000 * 2 ** retryRef.current, 10000);
        retryRef.current += 1;
        retryTimer = setTimeout(connect, delay);
      };

      socket.onerror = () => socket.close();
    }

    connect();

    return () => {
      closedByEffect = true;
      clearTimeout(retryTimer);
      socket?.close();
    };
  }, [pollId]);

  return { counts, connected };
}
