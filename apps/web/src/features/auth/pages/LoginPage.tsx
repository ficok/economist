import { LoginForm } from "@/features/auth/components/LoginForm";
import { Center, Button } from "@mantine/core";
import { Card } from "@/shared/components/card";
import { modals } from "@mantine/modals";
import { CreateUserForm } from "@/features/user/components/CreateUserForm";
import { useLocation, useNavigate } from "react-router";
import { useLogin } from "@/features/auth/hooks";
import type { LoginRequest } from "@/features/auth/types";

export function LoginPage() {
    const navigate = useNavigate();
    const location = useLocation();
    const loginMutation = useLogin();
    const from = location.state?.from?.pathname ?? "/person";
    
    function onSubmit(credentials: LoginRequest) {
        loginMutation.mutate(credentials, {
            onSuccess: () => navigate(from, { replace: true }),
        });
    }
    
    return (
        <Center component="main" mih="100vh" p="md">
            <Card border>
                <LoginForm onSubmit={onSubmit}/>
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