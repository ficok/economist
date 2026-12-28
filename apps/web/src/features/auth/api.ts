import { client } from "@/shared/http/client";
import { sessionResponseSchema, type LoginRequest } from "./types";

export const authApi = {
    login: (credentials: LoginRequest) =>
        client.post<unknown>("/auth/login", credentials, {
            logOperation: "auth.login",
            skipSessionBinding: true,
        }).then((response) => sessionResponseSchema.parse(response.data)),

    session: (signal: AbortSignal) =>
        client.get<unknown>("/auth/session", {
            logOperation: "auth.session",
            skipSessionBinding: true,
            signal,
        }).then((response) => sessionResponseSchema.parse(response.data)),

    logout: (sessionId: string) =>
        client.post("/auth/logout", undefined, {
            logOperation: "auth.logout",
            headers: { "X-Session-ID": sessionId },
        }),
};
