import { LoginForm } from "@/features/auth/components/LoginForm";
import { Alert, Center, Button } from "@mantine/core";
import { Card } from "@/shared/components/card";
import { modals } from "@mantine/modals";
import { CreateUserForm } from "@/features/user/components/CreateUserForm";
import { Navigate, useLocation } from "react-router";
import { useAuthStore } from "@/shared/http/authStore";
import axios from "axios";
import { useLogin } from "@/features/auth/hooks";
import type { LoginRequest } from "@/features/auth/types";

export function LoginPage() {
    const session = useAuthStore((s) => s.session);
    const location = useLocation();
    const loginMutation = useLogin();
    const from = location.state?.from ?? "/person";
    if (session) return <Navigate to={from} replace />;

    function onSubmit(credentials: LoginRequest) {
        if (!loginMutation.isPending) loginMutation.mutate(credentials);
    }

    const invalidCredentials = axios.isAxiosError(loginMutation.error) &&
        loginMutation.error.response?.status === 401;
    
    return (
        <Center component="main" mih="100vh" p="md">
            <Card border>
                <LoginForm onSubmit={onSubmit}/>
                {loginMutation.isError && (
                    <Alert color="red" role="alert">
                        {invalidCredentials ? "Incorrect username or password." : "Could not sign in. Try again."}
                    </Alert>
                )}
                <Button
                    type="button"
                    variant="subtle"
                    onClick={() => {
                    const id = modals.open({
                        title: "Add user",
                        children: <CreateUserForm onDone={() => modals.close(id)} />
                        });
                    }}>
                    Sign up
                </Button>
            </Card>
        </Center>
    )
}