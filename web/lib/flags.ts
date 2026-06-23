export type Flag = {
  key: string;
  enabled: boolean;
  variants?: { key: string; weight: number }[];
  updated?: string;
};

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

export async function fetchFlags(): Promise<Flag[]> {
  const res = await fetch(`${API_URL}/flags`, { cache: "no-store" });
  if (!res.ok) throw new Error("failed to load flags");
  return res.json();
}

export async function upsertFlag(flag: Flag): Promise<Flag> {
  const res = await fetch(`${API_URL}/flags`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(flag),
  });
  if (!res.ok) throw new Error(await res.text());
  return res.json();
}

export function streamUrl(): string {
  return `${API_URL}/flags/stream`;
}
