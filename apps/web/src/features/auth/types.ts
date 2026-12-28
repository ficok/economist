import { z } from "zod";
import { isCorrelationId } from "@/shared/logging";

export const loginRequestSchema = z.object({
    username: z
        .string().trim().min(1).max(60),
    password: z
        .string().trim().min(1).max(50),
});

export const sessionResponseSchema = z.object({
    user_id: z.number().int().positive(),
    session_id: z.string().refine(isCorrelationId),
}).transform(({ user_id, session_id }) => ({ userId: user_id, sessionId: session_id }));

export type LoginRequest = z.infer<typeof loginRequestSchema>;
