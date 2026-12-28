import { useAuthStore } from "@/shared/http/authStore";
import { useMutation } from "@tanstack/react-query";
import { authApi } from "./api";

export function useLogin() {
    const setToken = useAuthStore((s) => s.setToken);
    
    return useMutation({
        meta: { logOperation: "auth.login" },
        mutationFn: authApi.login,
        onSuccess: (data) => setToken(data.access_token)
    })
}