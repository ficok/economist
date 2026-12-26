import { z } from "zod";
export const createPersonSchema = z.object({
    name: z
        .string()
        .trim()
        .min(1, "Name is required")
        .max(30, "Name must be at most 30 characters"),
    surname: z
        .string()
        .trim()
        .min(1, "Surname is required")
        .max(30, "Surname must be at most 30 characters"),
    email: z
        .string().trim().max(254, "Email can't be longer than 254 characters").nullable(),
    phone: z
        .string().trim().max(20, "Phone must be at most 20 characters").nullable(),
});

export const searchPersonsParamsSchema = z.object({
    name: z.string().trim().nullable(),
    surname: z.string().trim().nullable(),
    keyword: z.string().trim().nullable(),
    email: z.string().trim().nullable(),
    phone: z.string().trim().nullable(),
    no_assigned_user: z.boolean().nullable(),
});

export const personSchema = z.object({
    id: z.number().int().positive(),
    name: z.string().trim(),
    surname: z.string().trim(),
    email: z.string().trim().nullable(),
    phone: z.string().trim().nullable(),
    created_at: z.string(),
})

export type Person = z.infer<typeof personSchema>
export type CreatePerson = z.infer<typeof createPersonSchema>;
export type SearchPersonsParams = z.infer<typeof searchPersonsParamsSchema>;

export const emptySearchPersonsParams: SearchPersonsParams 
    = { name: null, surname: null, keyword: null, email: null, phone: null, no_assigned_user: null }