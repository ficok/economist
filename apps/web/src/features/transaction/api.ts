import { client } from "@/shared/http/client";
import type { CreateTransaction, SearchTransactionsParams, Transaction } from "./types";

export const transactionApi = {
    search: (params: SearchTransactionsParams, signal: AbortSignal) =>
        client.post<Transaction[]>("/transactions/search", params, { signal }).then((r) => r.data),

    create: (input: CreateTransaction) =>
        client.post<number>("/transactions", input).then((r) => r.data),

    delete: (id: number) =>
        client.delete(`/transactions/${id}`).then(() => undefined),
};
