import { ApiError } from "./apiError";

interface ApiErrorResponse {
    error?: {
        code?: string;
        message?: string;
    };
}

async function request<T>(
    path: string,
    init: RequestInit = {},
): Promise<T> {
    const headers = new Headers(init.headers);
    headers.set("Accept", "application/json");

    if (init.body !== undefined && !headers.has("Content-Type")) {
        headers.set("Content-Type", "application/json");
    }

    let response: Response;

    try {
        response = await fetch(path, {
            ...init,
            headers,
        });
    } catch {
        throw new ApiError(
            0,
            "NETWORK_ERROR",
            "coudn't connect to the server.",
        );
    }

    if (response.status === 204) {
        if (!response.ok) {
            throw new ApiError(
                response.status,
                "HTTP_ERROR",
                "the request failed.",
            );
        }

        return undefined as T;
    }

    const text = await response.text();
    let data: unknown;

    if (text.length > 0) {
        try {
            data = JSON.parse(text);
        } catch {
            if (response.ok) {
                throw new ApiError(
                    response.status,
                    "INVALID_RESPONSE",
                    "the server returned an invalid response",
                );
            }
        }
    }

    if (!response.ok) {
        const errorBody = data as ApiErrorResponse | undefined;

        throw new ApiError(
            response.status,
            errorBody?.error?.code ?? "HTTP_ERROR",
            errorBody?.error?.message ?? "the request failed.",
        );
    }

    return data as T;
}

export const apiClient = {
    get<T>(path: string): Promise<T> {
        return request<T>(path);
    },

    post<T>(path: string, body: unknown): Promise<T> {
        return request<T>(path, {
            method: "POST",
            body: JSON.stringify(body),
        });
    },

    delete(path: string): Promise<void> {
        return request<void>(path, {
            method: "DELETE",
        });
    },
};