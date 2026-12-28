import axios, { type InternalAxiosRequestConfig } from "axios";
import { useAuthStore } from "@/shared/http/authStore";
import { clientId, isCorrelationId, logEvent, newCorrelationId } from "@/shared/logging";

declare module "axios" {
    interface AxiosRequestConfig {
        logOperation?: string;
    }
}

export const client = axios.create({
    baseURL: "/api",
    timeout: 10_000,
    headers: { "Content-Type": "application/json"},
    //withCredentials: true,
});

interface RequestLog {
    requestId: string;
    userId?: number;
    sessionId?: string;
    started: number;
}

const requests = new WeakMap<InternalAxiosRequestConfig, RequestLog>();

function requestFields(config?: InternalAxiosRequestConfig, responseId?: unknown) {
    const request = config && requests.get(config);
    return {
        request_id: isCorrelationId(responseId) ? responseId : request?.requestId,
        user_id: request?.userId,
        session_id: request?.sessionId,
        duration_ms: request && Math.round(performance.now() - request.started),
    };
}

export function failedRequestFields(error: unknown) {
    if (axios.isAxiosError(error)) {
        return requestFields(error.config, error.response?.headers["x-request-id"]);
    }
    return {};
}

client.interceptors.request.use(
    (config) => {
        const { session } = useAuthStore.getState();
        if (session && !config.headers.has("Authorization")) {
            config.headers.set("Authorization", `Bearer ${session.accessToken}`);
        }

        const requestId = newCorrelationId();
        config.headers.set("X-Request-ID", requestId);
        config.headers.set("X-Client-ID", clientId);
        const activeSession = session && config.headers.get("Authorization") === `Bearer ${session.accessToken}`
            ? session
            : undefined;
        requests.set(config, {
            requestId,
            userId: activeSession?.userId,
            sessionId: activeSession?.sessionId,
            started: performance.now(),
        });
        return config;
    },
    undefined,
    // Bind the token before the active account can change.
    { synchronous: true },
);

client.interceptors.response.use(
    (res) => {
        logEvent("info", "web.http", res.config.logOperation ?? "request", "ok", {
            ...requestFields(res.config, res.headers["x-request-id"]),
            status: res.status,
        });
        return res;
    },
    (error: unknown) => {
        if (!axios.isAxiosError(error)) {
            logEvent("error", "web.http", "request", "failed", { error_code: "unexpected_error" });
            return Promise.reject(error);
        }

        const status = error.response?.status;
        const canceled = axios.isCancel(error);
        const timedOut = error.code === "ECONNABORTED" || error.code === "ETIMEDOUT";
        const rejected = status !== undefined && status >= 400 && status < 500;
        const fields = requestFields(error.config, error.response?.headers["x-request-id"]);
        logEvent(
            canceled ? "info" : rejected ? "warn" : "error",
            "web.http",
            error.config?.logOperation ?? "request",
            canceled ? "canceled" : rejected ? "rejected" : "failed",
            {
                ...fields,
                status,
                error_code: canceled ? "canceled" : timedOut ? "timeout" : status ? "http_error" : "no_response",
            },
        );

        if (status === 401) {
            const { session, clearSession } = useAuthStore.getState();
            if (session && error.config?.headers.get("Authorization") === `Bearer ${session.accessToken}`) {
                clearSession();
            }
        }
        return Promise.reject(error);
    },
);
