import { useEffect, useRef, useState } from "react";

export const useGasWebSocket = (url) => {
  const [gasData, setGasData] = useState(null);
  const [status, setStatus] = useState("DISCONNECTED");

  const wsRef = useRef(null);
  const reconnectRef = useRef(null);

  useEffect(() => {
    let closed = false;

    const connect = () => {
      if (closed) return;

      setStatus("CONNECTING");
      const ws = new WebSocket(url);
      wsRef.current = ws;

      ws.onopen = () => {
        console.log("WS connected");
        setStatus("CONNECTED");
      };

      ws.onmessage = (e) => {
        try {
          const data = JSON.parse(e.data);
          setGasData(data);
        } catch (err) {
          console.error(err);
        }
      };

      ws.onerror = (err) => {
        console.error("WS error", err);
      };

      ws.onclose = () => {
        if (closed) return;

        setStatus("DISCONNECTED");
        reconnectRef.current = setTimeout(connect, 3000);
      };
    };

    connect();

    return () => {
      closed = true;

      if (reconnectRef.current) {
        clearTimeout(reconnectRef.current);
      }

      if (wsRef.current) {
        wsRef.current.close();
      }
    };
  }, [url]);

  return { gasData, status };
};