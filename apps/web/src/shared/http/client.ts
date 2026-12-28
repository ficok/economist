import axios from "axios";
import { useAuthStore } from "@/shared/http/authStore";

export const client = axios.create({
    baseURL: "/api",
    timeout: 10_000,
    headers: { "Content-Type": "application/json"},
    //withCredentials: true,
});

client.interceptors.request.use(
    (config) => {
        const token = useAuthStore.getState().session?.accessToken;
        if (token && !config.headers.has("Authorization")) {
            config.headers.set("Authorization", `Bearer ${token}`);
        }
        return config;
    },
    undefined,
    // Bind the token before the active account can change.
    { synchronous: true },
);

client.interceptors.response.use(
    (res) => res,
    (error) => {
        if (axios.isAxiosError(error) && error.response?.status === 401) {
            const { session, clearSession } = useAuthStore.getState();
            if (session && error.config?.headers.get("Authorization") === `Bearer ${session.accessToken}`) {
                clearSession();
            }
        }
        return Promise.reject(error);
    }
)
