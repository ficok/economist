import { create } from "zustand";

interface Session {
    accessToken: string;
    userId: number;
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
        const claims = JSON.parse(atob(payload)) as { sub?: unknown } | null;
        const subject = claims?.sub;
        const userId = typeof subject === "string" && /^[0-9]+$/.test(subject)
            ? Number(subject)
            : NaN;
        if (!Number.isInteger(userId) || userId <= 0 || userId > 2_147_483_647) {
            throw new Error("Invalid session user ID");
        }

        set({ session: { accessToken, userId } });
    },
    clearSession: () => set({ session: null }),
}));
