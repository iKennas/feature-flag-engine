"use client";

import { useCallback, useEffect, useState } from "react";
import { fetchFlags, streamUrl, upsertFlag, type Flag } from "../lib/flags";

export default function Dashboard() {
  const [flags, setFlags] = useState<Flag[]>([]);
  const [status, setStatus] = useState<"connecting" | "live" | "offline">("connecting");
  const [newKey, setNewKey] = useState("");

  const reload = useCallback(async () => {
    try {
      setFlags(await fetchFlags());
    } catch {
      setStatus("offline");
    }
  }, []);

  useEffect(() => {
    reload();
    const source = new EventSource(streamUrl());
    source.addEventListener("connected", () => setStatus("live"));
    source.addEventListener("flag_update", () => reload());
    source.onerror = () => setStatus("offline");
    return () => source.close();
  }, [reload]);

  async function toggle(flag: Flag) {
    await upsertFlag({ ...flag, enabled: !flag.enabled });
    await reload();
  }

  async function addFlag(e: React.FormEvent) {
    e.preventDefault();
    if (!newKey.trim()) return;
    await upsertFlag({ key: newKey.trim(), enabled: false, variants: [] });
    setNewKey("");
    await reload();
  }

  return (
    <main style={{ maxWidth: 720, margin: "0 auto", padding: "2rem" }}>
      <header style={{ marginBottom: "2rem" }}>
        <h1 style={{ margin: 0 }}>Feature Flag Engine</h1>
        <p style={{ color: "#94a3b8" }}>
          Redis Pub/Sub keeps every client in sync when flags change.
        </p>
        <span
          style={{
            display: "inline-block",
            padding: "4px 10px",
            borderRadius: 999,
            fontSize: 12,
            background: status === "live" ? "#14532d" : "#7f1d1d",
          }}
        >
          {status === "live" ? "● live" : status === "connecting" ? "… connecting" : "○ offline"}
        </span>
      </header>

      <form onSubmit={addFlag} style={{ display: "flex", gap: 8, marginBottom: 24 }}>
        <input
          value={newKey}
          onChange={(e) => setNewKey(e.target.value)}
          placeholder="new-flag-key"
          style={{ flex: 1, padding: 8, borderRadius: 6, border: "1px solid #334155", background: "#1e293b", color: "#fff" }}
        />
        <button type="submit" style={{ padding: "8px 16px", borderRadius: 6, border: 0, background: "#3b82f6", color: "#fff" }}>
          Add flag
        </button>
      </form>

      <ul style={{ listStyle: "none", padding: 0, display: "grid", gap: 12 }}>
        {flags.map((flag) => (
          <li
            key={flag.key}
            style={{
              display: "flex",
              justifyContent: "space-between",
              alignItems: "center",
              padding: 16,
              borderRadius: 8,
              background: "#1e293b",
              border: "1px solid #334155",
            }}
          >
            <div>
              <strong>{flag.key}</strong>
              {flag.variants && flag.variants.length > 0 && (
                <div style={{ fontSize: 12, color: "#94a3b8", marginTop: 4 }}>
                  A/B: {flag.variants.map((v) => `${v.key} (${v.weight * 100}%)`).join(", ")}
                </div>
              )}
            </div>
            <button
              onClick={() => toggle(flag)}
              style={{
                padding: "6px 14px",
                borderRadius: 6,
                border: 0,
                background: flag.enabled ? "#22c55e" : "#475569",
                color: "#fff",
                cursor: "pointer",
              }}
            >
              {flag.enabled ? "ON" : "OFF"}
            </button>
          </li>
        ))}
        {flags.length === 0 && <li style={{ color: "#64748b" }}>No flags yet — add one above.</li>}
      </ul>
    </main>
  );
}
