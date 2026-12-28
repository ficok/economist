import { client } from "@/shared/http/client";

import type {
    LoginRequest,
    LoginResponse,
} from "@/features/auth/types";

export const authApi = {
    login: async (credentials: LoginRequest) =>
        await client.post<LoginResponse>("/auth/login", credentials, { logOperation: "auth.login" }).then((r) => r.data),
}