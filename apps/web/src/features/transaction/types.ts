import { z } from "zod";

const transactionTypeSchema = z.literal([1, 2], { error: "Select a transaction type" });
const currencySchema = z.literal([941, 978, 840], { error: "Select a currency" });

export type TransactionType = z.infer<typeof transactionTypeSchema>;
export type Currency = z.infer<typeof currencySchema>;

export const transactionTypeLabels: Record<TransactionType, string> = {
    1: "Income",
    2: "Expense",
};

export const currencyLabels: Record<Currency, string> = {
    941: "RSD",
    978: "EUR",
    840: "USD",
};

export const transactionTypeOptions = Object.entries(transactionTypeLabels).map(
    ([value, label]) => ({ value, label }),
);

export const currencyOptions = ([941, 978, 840] as const).map((id) => ({
    value: String(id),
    label: currencyLabels[id],
}));

export function selectId(value: string): number | undefined {
    return value === "" ? undefined : Number(value);
}

const dateSchema = z.iso.date({ error: "Enter a valid date" })
    .refine((value) => !value.startsWith("0000-"), "Enter a valid date");

export const createTransactionSchema = z.object({
    type_id: transactionTypeSchema,
    currency_id: currencySchema,
    value: z.string()
        .regex(/^(0|[1-9][0-9]{0,14})(\.[0-9]{1,4})?$/, "Enter up to 15 digits before the decimal point and 4 after it")
        .refine((value) => /[1-9]/.test(value), "Amount must be greater than zero"),
    date: dateSchema,
});

export const searchTransactionsSchema = z.object({
    type_id: transactionTypeSchema.optional(),
    currency_id: currencySchema.optional(),
    date_from: z.union([dateSchema, z.literal("")]).optional(),
    date_to: z.union([dateSchema, z.literal("")]).optional(),
}).refine(
    ({ date_from, date_to }) => !date_from || !date_to || date_from <= date_to,
    { path: ["date_to"], error: "End date must be on or after the start date" },
);

export type CreateTransaction = z.infer<typeof createTransactionSchema>;
export type SearchTransactionsParams = z.infer<typeof searchTransactionsSchema>;

export type Transaction = CreateTransaction & {
    id: number;
    created_at: string;
};
