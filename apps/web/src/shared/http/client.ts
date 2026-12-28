import axios, { type InternalAxiosRequestConfig } from "axios";
import { useAuthStore } from "@/shared/http/authStore";
import { clientId, isCorrelationId, logEvent, newCorrelationId } from "@/shared/logging";

declare module "axios" {
    interface AxiosRequestConfig {
        logOperation?: string;
        skipSessionBinding?: boolean;
    }
}

export const client = axios.create({
    baseURL: "/api",
    timeout: 10_000,
    headers: { "Content-Type": "application/json"},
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
        if (!config.skipSessionBinding && session && !config.headers.has("X-Session-ID")) {
            config.headers.set("X-Session-ID", session.sessionId);
        }

        const requestId = newCorrelationId();
        config.headers.set("X-Request-ID", requestId);
        config.headers.set("X-Client-ID", clientId);
        const activeSession = session && config.headers.get("X-Session-ID") === session.sessionId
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
    // Capture the UI session before the active account can change.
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

        const auth = useAuthStore.getState();
        if (auth.session && auth.session.sessionId === fields.session_id) {
            if (status === 401) {
                auth.setSession(null);
            } else if (status === 409 && error.response?.data?.code === "session_changed") {
                auth.restoreSession();
            }
        }
        return Promise.reject(error);
    },
);
