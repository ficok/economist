import { client } from "@/shared/http/client";
import type { CreateTransaction, SearchTransactionsParams, Transaction, TransactionBalance, TransactionSource } from "./types";

export const transactionApi = {
    categories: (signal: AbortSignal) =>
        client.get<string[]>("/transactions/categories", { signal, logOperation: "transaction.categories" }).then((r) => r.data),

    sources: (signal: AbortSignal) =>
        client.get<TransactionSource[]>("/transactions/sources", { signal, logOperation: "transaction.sources" }).then((r) => r.data),

    balance: (asOf: string, signal: AbortSignal) =>
        client.get<TransactionBalance>("/transactions/balance", {
            params: { as_of: asOf },
            signal,
            logOperation: "transaction.balance",
        }).then((r) => r.data),

    search: (params: SearchTransactionsParams, signal: AbortSignal) =>
        client.post<Transaction[]>("/transactions/search", params, { signal, logOperation: "transaction.search" }).then((r) => r.data),

    create: (input: CreateTransaction) =>
        client.post<number>("/transactions", input, { logOperation: "transaction.create" }).then((r) => r.data),

    delete: (id: number) =>
        client.delete(`/transactions/${id}`, { logOperation: "transaction.delete" }).then(() => undefined),
};
