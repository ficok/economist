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
});

export const searchPersonsParamsSchema = z.object({
    name: z
        .string()
        .trim(),
    surname: z
        .string()
        .trim(),
    keyword: z
        .string()
        .trim(),
});

export const personSchema = z.object({
    id: z.number().lt(0),
    name: z.string().trim(),
    surname: z.string().trim(),
    createdAt: z.date(),
})

export type Person = z.infer<typeof personSchema>
export type CreatePerson = z.infer<typeof createPersonSchema>;
export type SearchPersonsParams = z.infer<typeof searchPersonsParamsSchema>;

export const emptySearchPersonsParams: SearchPersonsParams = { name: "", surname: "", keyword: ""}