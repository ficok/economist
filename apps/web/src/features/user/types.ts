import { z } from "zod";

export const userSchema = z.object({
    id: z.number().int().positive(),
    username: z.string().trim(),
    active: z.boolean(),
    email: z.string().trim().nullable(),
    phone: z.string().trim().nullable(),
    created_at: z.string()
});

export const createUserSchema = z.object({
    username: z.string().trim().min(1, "username is required").max(60, "username can't be longer that 60 characters"),
    password: z.string().trim().min(8, "Password must be at least 8 characters long").max(30),
    email: z.string().trim().max(254, "Email address can't be longer than 254 characters"),
    phone: z.string().trim().max(20, "Phone number can't be longer than 20 digits"),
    person_id: z.number().optional()
});

export const searchUsersParamsSchema = z.object({
    keyword: z.string().trim().nullable(),
    active: z.boolean().nullable(),
});

export type User = z.infer<typeof userSchema>;
export type CreateUser = z.infer<typeof createUserSchema>;
export type SearchUsersParams = z.infer<typeof searchUsersParamsSchema>;

export const emptySearchUsersParams: SearchUsersParams = {
    keyword: null, active: null
};