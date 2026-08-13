import { useEffect, useRef, useState } from "react";

export const useGasWebSocket = (url, onMessage, enabled = true, onHistory) => {
  const [gasData, setGasData] = useState(null);
  const [feeStatistics, setFeeStatistics] = useState(null);
  const [status, setStatus] = useState("DISCONNECTED");

  const wsRef = useRef(null);
  const reconnectRef = useRef(null);

  useEffect(() => {
    if (!enabled) return undefined;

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
          const message = JSON.parse(e.data);
          const payload = message.data ?? message;

          if (message.type === "gas_prediction_history") {
            if (!Array.isArray(payload)) return;
            onHistory?.(payload);
            if (payload.length) {
              setGasData(payload[payload.length - 1]);
            }
            return;
          }

          if (message.type === "fee_statistics") {
            setFeeStatistics(payload);
            return;
          }

          setGasData(payload);
          onMessage?.(payload);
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
  }, [url, onMessage, onHistory, enabled]);

  return { gasData, feeStatistics, status };
};
