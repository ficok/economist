import { Form } from "@/shared/components/form";
import { loginRequestSchema, type LoginRequest } from "@/features/auth/types";
import { authApi } from "@/features/auth/api";
import { TextInput } from "@mantine/core";

type LoginFormProps = {
    onSubmit: (creds: LoginRequest) => void;
}
 
export function LoginForm({ onSubmit }: LoginFormProps) {
    return (
        <Form
            schema={loginRequestSchema}
            mainButtonText="Login"
            showAltButton
            direction="column"
            onSearch={onSubmit}
        >
            {({ register, formState: { errors }}) => (
                <>
                    <TextInput
                        label="Username"
                        placeholder="Enter your username"
                        withAsterisk
                        {...register("username")}
                    />
                    <TextInput
                        label="Password"
                        placeholder="Enter your password"
                        withAsterisk
                        type="password"
                        {...register("password")}
                    />
                    {errors.username && (<p role="alert">{errors.username.message}</p>)}
                    {errors.password && (<p role="alert">{errors.password.message}</p>)}
                </>
            )}
        </Form>
    )
}