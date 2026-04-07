import { http } from "./http";
import type { AuthUser } from "./auth";
import type { PurgeConfigItem } from "./domains";

export interface ConfigCenterPayload {
  items: PurgeConfigItem[];
  users: AuthUser[];
}

export interface SavePurgeConfigRequest {
  id?: number;
  domain: string;
  zoneId: string;
  ruleName: string;
  ruleLabel: string;
  purgeType: "hostname" | "prefix";
  hostnames: string[];
  prefixes: string[];
  allowedUsers: string[];
}

export interface SaveUserRequest {
  id?: number;
  username: string;
  password?: string;
  role: "admin" | "user";
  larkUserId: string;
}

export async function getConfigCenter(): Promise<ConfigCenterPayload> {
  const response = await http.get("/configs");
  const payload = response.data.data as Partial<ConfigCenterPayload> | null;
  return {
    items: Array.isArray(payload?.items) ? payload.items : [],
    users: Array.isArray(payload?.users) ? payload.users : [],
  };
}

export async function createPurgeConfig(payload: SavePurgeConfigRequest): Promise<void> {
  await http.post("/configs", payload);
}

export async function updatePurgeConfig(payload: SavePurgeConfigRequest): Promise<void> {
  await http.put(`/configs/${payload.id}`, payload);
}

export async function deletePurgeConfig(id: number): Promise<void> {
  await http.delete(`/configs/${id}`);
}

export async function createUser(payload: SaveUserRequest): Promise<void> {
  await http.post("/users", payload);
}

export async function updateUser(payload: SaveUserRequest): Promise<void> {
  await http.put(`/users/${payload.id}`, payload);
}

export async function deleteUser(id: number): Promise<void> {
  await http.delete(`/users/${id}`);
}
