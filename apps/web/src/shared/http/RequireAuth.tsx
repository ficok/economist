import { modals } from "@mantine/modals";
import { useAuthStore } from "./authStore";
import { useLocation, Navigate, Outlet } from "react-router";
import { useEffect } from "react";

export function RequireAuth() {
    const sessionId = useAuthStore((s) => s.session?.sessionId);
    const location = useLocation();

    useEffect(() => {
        if (sessionId) return () => modals.closeAll();
    }, [sessionId]);

    if (!sessionId) {
        return <Navigate to="/login" state={{ from: location }} replace />;
    }

    return <Outlet key={sessionId} />;
}
