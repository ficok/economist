import { modals } from "@mantine/modals";
import { useQueryClient } from "@tanstack/react-query";
import { useAuthStore } from "./authStore";
import { useLocation, Navigate, Outlet } from "react-router";
import { useEffect } from "react";

export function RequireAuth() {
    const userId = useAuthStore((s) => s.session?.userId);
    const queryClient = useQueryClient();
    const location = useLocation();
    
    useEffect(() => {
        if (userId === undefined) {
            queryClient.clear();
            return;
        }
        return () => modals.closeAll();
    }, [userId, queryClient]);
    
    if (userId === undefined) {
        return <Navigate to="/login" state={{ from: location }} replace />;
    }
    
    return <Outlet key={userId} />;
}
