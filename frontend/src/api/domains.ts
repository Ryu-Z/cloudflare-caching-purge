import { http } from "./http";

export interface Rule {
  name: string;
  label: string;
  type: "hostname" | "prefix";
  hostnames?: string[];
  prefixes?: string[];
}

export interface PurgeConfigItem {
  id: number;
  domain: string;
  zoneId: string;
  ruleName: string;
  ruleLabel: string;
  purgeType: "hostname" | "prefix";
  hostnames: string[];
  prefixes: string[];
  allowedUsers: string[];
}

export interface DomainsPayload {
  appName: string;
  items: PurgeConfigItem[];
}

export async function getDomains(): Promise<DomainsPayload> {
  const response = await http.get("/domains");
  return response.data.data as DomainsPayload;
}

export async function purge(domain: string, ruleName: string): Promise<void> {
  await http.post("/purge", { domain, ruleName });
}
