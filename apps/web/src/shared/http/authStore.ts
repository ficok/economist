import { create } from "zustand";

export interface Session {
    userId: number;
    sessionId: string;
}

interface AuthState {
    ready: boolean;
    session: Session | null;
    setSession: (session: Session | null) => void;
    restoreSession: () => void;
}

export const useAuthStore = create<AuthState>((set) => ({
    ready: false,
    session: null,
    setSession: (session) => set({ ready: true, session }),
    restoreSession: () => set({ ready: false, session: null }),
}));
