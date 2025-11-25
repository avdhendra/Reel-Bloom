// lib/http.ts
import axios, { AxiosError } from "axios";
import { emitSession401 } from "./session-events";

const baseURL = process.env.NEXT_PUBLIC_API_BASE_URL || "http://localhost:8080/v1";

let auth401Count = 0; // counts 401s this session (in-memory)

export const api = axios.create({
  baseURL,
  withCredentials: true, // send/receive cookies
  headers: {
    "Content-Type": "application/json",
  },
  timeout: 15000,
});

api.interceptors.request.use(
  (config) => {
    // If needed, attach extra headers here (e.g., non-cookie tokens)
    return config;
  },
  (error) => Promise.reject(error)
);

api.interceptors.response.use(
  (response) => response,
  (error: AxiosError) => {
    const status = error.response?.status;
    const url = error.config?.url || "";
    console.log('url',url)
    const isAuthEndpoint =
      url.includes("/auth/login") || url.includes("/auth/signup");
      console.log("log",isAuthEndpoint)

    if (status === 401 && !isAuthEndpoint) {
      auth401Count += 1;
      emitSession401(auth401Count);
    }
    console.log('error',error)

    return Promise.reject(error);
  }
);
