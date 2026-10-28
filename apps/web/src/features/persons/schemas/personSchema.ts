import { z } from "zod";
export const personSchema = z.object({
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

export type PersonFormValues = z.infer<typeof personSchema>;