import { z } from "zod";

export const loginRequestSchema = z.object({
    username: z
        .string().trim().min(1).max(60),
    password: z
        .string().trim().min(1).max(50),
});

export const loginResponseSchema = z.object({
    access_token: z.string()
})

export type LoginRequest = z.infer<typeof loginRequestSchema>;
export type LoginResponse = z.infer<typeof loginResponseSchema>;