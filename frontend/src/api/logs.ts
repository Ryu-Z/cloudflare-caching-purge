import { http } from "./http";

export interface LogItem {
  id: number;
  operator: string;
  domain: string;
  ruleName: string;
  ruleLabel: string;
  purgeType: string;
  payload: string;
  cfResponse: string;
  status: string;
  errorMessage: string;
  createdAt: string;
}

export interface LogsPayload {
  items: LogItem[];
  page: number;
  pageSize: number;
  total: number;
}

export async function getLogs(page = 1, pageSize = 10): Promise<LogsPayload> {
  const response = await http.get("/logs", { params: { page, pageSize } });
  const payload = response.data.data as Partial<LogsPayload> | null;
  return {
    items: Array.isArray(payload?.items) ? payload.items : [],
    page: typeof payload?.page === "number" ? payload.page : page,
    pageSize: typeof payload?.pageSize === "number" ? payload.pageSize : pageSize,
    total: typeof payload?.total === "number" ? payload.total : 0,
  };
}
