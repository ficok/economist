import axios from "axios";
import { Alert, Button, Center, Loader, Stack } from "@mantine/core";
import { useEffect, useState, type PropsWithChildren } from "react";
import { authApi } from "@/features/auth/api";
import { useAuthStore } from "@/shared/http/authStore";

export function SessionBootstrap({ children }: PropsWithChildren) {
    const ready = useAuthStore((s) => s.ready);
    const setSession = useAuthStore((s) => s.setSession);
    const [attempt, setAttempt] = useState(0);
    const [failed, setFailed] = useState(false);

    useEffect(() => {
        if (ready) return;

        const controller = new AbortController();
        authApi.session(controller.signal).then(
            (session) => {
                if (!controller.signal.aborted) setSession(session);
            },
            (error: unknown) => {
                if (controller.signal.aborted) return;
                if (axios.isAxiosError(error) && error.response?.status === 401) {
                    setSession(null);
                } else {
                    setFailed(true);
                }
            },
        );
        return () => controller.abort();
    }, [ready, attempt, setSession]);

    if (ready) return children;

    return (
        <Center component="main" mih="100vh" p="md">
            {failed ? (
                <Stack align="center">
                    <Alert color="red" role="alert">Could not check your session.</Alert>
                    <Button onClick={() => {
                        setFailed(false);
                        setAttempt((value) => value + 1);
                    }}>Retry</Button>
                </Stack>
            ) : <Loader aria-label="Checking your session" />}
        </Center>
    );
}
