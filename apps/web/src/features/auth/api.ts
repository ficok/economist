import { client } from "@/shared/http/client";
import { useAuthStore } from "@/shared/http/authStore";

import type {
    LoginRequest,
    LoginResponse,
} from "@/features/auth/types";

export const authApi = {
    login: async (credentials: LoginRequest) =>
        await client.post<LoginResponse>("/auth/login", credentials).then((r) => r.data),
}