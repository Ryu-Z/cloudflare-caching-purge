import { http } from "./http";

export interface AuthUser {
  id: number;
  username: string;
  role: "admin" | "user";
  larkUserId: string;
}

export interface LoginPayload {
  token: string;
  user: AuthUser;
}

export async function login(username: string, password: string): Promise<LoginPayload> {
  const response = await http.post("/auth/login", { username, password });
  return response.data.data as LoginPayload;
}

export async function getCurrentUser(): Promise<AuthUser> {
  const response = await http.get("/auth/me");
  return response.data.data as AuthUser;
}
