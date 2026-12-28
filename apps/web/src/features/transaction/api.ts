import { client } from "@/shared/http/client";
import type { CreateTransaction, SearchTransactionsParams, Transaction } from "./types";

export const transactionApi = {
    search: (params: SearchTransactionsParams, signal: AbortSignal) =>
        client.post<Transaction[]>("/transactions/search", params, { signal, logOperation: "transaction.search" }).then((r) => r.data),

    create: (input: CreateTransaction) =>
        client.post<number>("/transactions", input, { logOperation: "transaction.create" }).then((r) => r.data),

    delete: (id: number) =>
        client.delete(`/transactions/${id}`, { logOperation: "transaction.delete" }).then(() => undefined),
};
