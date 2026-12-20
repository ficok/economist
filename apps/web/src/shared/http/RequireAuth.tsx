import { useQueryClient } from "@tanstack/react-query";
import { useAuthStore } from "./authStore";
import { useLocation, Navigate, Outlet } from "react-router";
import { useEffect } from "react";

export function RequireAuth() {
    const isAuthenticated = useAuthStore((s) => s.accessToken !== null);
    const queryClient = useQueryClient();
    const location = useLocation();
    
    useEffect(() => {
        if (!isAuthenticated) queryClient.clear();
    }, [isAuthenticated, queryClient]);
    
    if (!isAuthenticated) {
        return <Navigate to="/login" state={{ from: location }} replace />;
    }
    
    return <Outlet />
}