import { useAuthStore } from "@/shared/http/authStore";
import { useMutation } from "@tanstack/react-query";
import { authApi } from "./api";

export function useLogin() {
    const setSession = useAuthStore((s) => s.setSession);

    return useMutation({
        meta: { logOperation: "auth.login" },
        mutationFn: authApi.login,
        onSuccess: setSession,
    });
}

export function useLogout() {
    return useMutation({
        meta: { logOperation: "auth.logout" },
        mutationFn: authApi.logout,
        onSuccess: (_data, sessionId) => {
            const auth = useAuthStore.getState();
            if (auth.session?.sessionId === sessionId) {
                auth.setSession(null);
            }
        },
    });
}
