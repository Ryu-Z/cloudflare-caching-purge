import axios from "axios";
import { clearToken, clearUser, getToken } from "../utils/storage";

export const http = axios.create({
  baseURL: "/api/v1",
  timeout: 10000,
});

http.interceptors.request.use((config) => {
  const token = getToken();
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

http.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      clearToken();
      clearUser();
    }
    const message =
      error.response?.data?.error ||
      error.response?.data?.message ||
      error.message ||
      "请求失败";
    return Promise.reject(new Error(message));
  },
);
