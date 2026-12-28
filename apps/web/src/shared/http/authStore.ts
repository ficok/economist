import { create } from "zustand";
import { isCorrelationId } from "@/shared/logging";

interface Session {
    accessToken: string;
    userId: number;
    sessionId?: string;
}

interface AuthState {
    session: Session | null;
    setToken: (token: string) => void;
    clearSession: () => void;
}

export const useAuthStore = create<AuthState>((set) => ({
    session: null,
    setToken: (accessToken) => {
        const parts = accessToken.split(".");
        if (parts.length !== 3 || parts.some((part) => !part)) {
            throw new Error("Invalid session token");
        }

        const payload = parts[1].replace(/-/g, "+").replace(/_/g, "/");
        const claims = JSON.parse(atob(payload)) as { sub?: unknown; sid?: unknown } | null;
        const subject = claims?.sub;
        const userId = typeof subject === "string" && /^[0-9]+$/.test(subject)
            ? Number(subject)
            : NaN;
        if (!Number.isInteger(userId) || userId <= 0 || userId > 2_147_483_647) {
            throw new Error("Invalid session user ID");
        }

        const sessionId = isCorrelationId(claims?.sid) ? claims.sid : undefined;
        set({ session: { accessToken, userId, sessionId } });
    },
    clearSession: () => set({ session: null }),
}));
