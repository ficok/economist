import { z } from "zod";

const transactionTypeSchema = z.literal([1, 2], { error: "Select a transaction type" });
const currencySchema = z.literal([941, 978, 840], { error: "Select a currency" });

export type TransactionType = z.infer<typeof transactionTypeSchema>;
export type Currency = z.infer<typeof currencySchema>;

export const incomeType = 1;
export const expenseType = 2;
export const categoryNameLimit = 80;
export const sourceNameLimit = 80;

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

export function displayTransactionDate(iso: string): string {
    const [year, month, day] = iso.split("-");
    return `${day}/${month}/${year}`;
}

const isoDateSchema = z.iso.date({ error: "Choose a valid transaction date" })
    .refine((value) => !value.startsWith("0000-"), "Choose a valid transaction date");

export function transactionDateToISO(display: string): string | undefined {
    const parts = /^(\d{2})\/(\d{2})\/(\d{4})$/.exec(display);
    if (!parts) return undefined;

    const [, day, month, year] = parts;
    const iso = `${year}-${month}-${day}`;
    return isoDateSchema.safeParse(iso).success ? iso : undefined;
}

export function localTransactionDate(now = new Date()): string {
    const year = String(now.getFullYear()).padStart(4, "0");
    const month = String(now.getMonth() + 1).padStart(2, "0");
    const day = String(now.getDate()).padStart(2, "0");
    return `${year}-${month}-${day}`;
}

const dateSchema = z.string().refine(
    (value) => transactionDateToISO(value) !== undefined,
    "Enter a valid date in dd/mm/yyyy format",
);

const sourceSelectionSchema = z.union([
    z.strictObject({
        name: z.string().refine(
            (name) => name.trim() !== "" && Array.from(name.trim()).length <= sourceNameLimit && !name.includes("\0"),
            `Enter a source name with up to ${sourceNameLimit} characters`,
        ),
    }),
    z.strictObject({ person_id: z.number().int().positive().max(2_147_483_647) }),
]);

export const createTransactionSchema = z.object({
    type_id: transactionTypeSchema,
    currency_id: currencySchema,
    value: z.string()
        .regex(/^(0|[1-9][0-9]{0,14})(\.[0-9]{1,4})?$/, "Enter up to 15 digits before the decimal point and 4 after it")
        .refine((value) => /[1-9]/.test(value), "Amount must be greater than zero"),
    date: isoDateSchema,
    category_names: z.array(z.string().refine(
        (name) => name.trim() !== "" && Array.from(name.trim()).length <= categoryNameLimit && !name.includes("\0"),
        `Enter a category name with up to ${categoryNameLimit} characters`,
    )).optional(),
    source: sourceSelectionSchema.nullish(),
    debt_person_id: z.number().int().positive().max(2_147_483_647).nullish(),
});

export const searchTransactionsSchema = z.object({
    type_id: transactionTypeSchema.optional(),
    currency_id: currencySchema.optional(),
    date_from: z.union([dateSchema, z.literal("")]).optional(),
    date_to: z.union([dateSchema, z.literal("")]).optional(),
}).refine(
    ({ date_from, date_to }) => {
        const from = transactionDateToISO(date_from ?? "");
        const to = transactionDateToISO(date_to ?? "");
        return !from || !to || from <= to;
    },
    { path: ["date_to"], error: "End date must be on or after the start date" },
);

export type CreateTransaction = z.infer<typeof createTransactionSchema>;
export type SourceSelection = z.infer<typeof sourceSelectionSchema>;
export type TransactionSource = { name: string; person_id: number | null };
export type SearchTransactionsParams = z.infer<typeof searchTransactionsSchema>;

export type Transaction = Omit<CreateTransaction, "category_names" | "source"> & {
    id: number;
    created_at: string;
    categories?: string[] | null;
    source_name?: string | null;
    debt_person_name?: string | null;
};

export type TransactionBalance = {
    currencies: { rsd: string; eur: string; usd: string };
    total_rsd: string | null;
    rates?: { currency: "EUR" | "USD"; date: string }[];
};
