import { skipToken, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useAuthStore } from "@/shared/http/authStore";
import { transactionApi } from "./api";
import type { CreateTransaction, SearchTransactionsParams } from "./types";

function requireActiveAccount(userId: number | undefined) {
    if (userId === undefined || useAuthStore.getState().session?.userId !== userId) {
        throw new Error("The transaction session is no longer active");
    }
}

export function useTransactionCategories() {
    const userId = useAuthStore((s) => s.session?.userId);
    return useQuery({
        queryKey: ["transactions", userId, "categories"],
        meta: { logOperation: "transaction.categories" },
        queryFn: userId === undefined
            ? skipToken
            : ({ signal }) => {
                requireActiveAccount(userId);
                return transactionApi.categories(signal);
            },
    });
}

export function useTransactionSources() {
    const userId = useAuthStore((s) => s.session?.userId);
    return useQuery({
        queryKey: ["transactions", userId, "sources"],
        meta: { logOperation: "transaction.sources" },
        queryFn: userId === undefined
            ? skipToken
            : ({ signal }) => {
                requireActiveAccount(userId);
                return transactionApi.sources(signal);
            },
    });
}

export function useTransactionBalance(asOf: string) {
    const userId = useAuthStore((s) => s.session?.userId);
    return useQuery({
        queryKey: ["transactions", userId, "balance", asOf],
        meta: { logOperation: "transaction.balance" },
        queryFn: userId === undefined
            ? skipToken
            : ({ signal }) => {
                requireActiveAccount(userId);
                return transactionApi.balance(asOf, signal);
            },
    });
}

export function useTransactions(params: SearchTransactionsParams) {
    const userId = useAuthStore((s) => s.session?.userId);
    return useQuery({
        queryKey: ["transactions", userId, "search", params],
        meta: { logOperation: "transaction.search" },
        queryFn: userId === undefined
            ? skipToken
            : ({ signal }) => {
                requireActiveAccount(userId);
                return transactionApi.search(params, signal);
            },
    });
}

export function useCreateTransaction() {
    const userId = useAuthStore((s) => s.session?.userId);
    const queryClient = useQueryClient();
    return useMutation({
        mutationKey: ["transactions", userId, "create"],
        meta: { logOperation: "transaction.create" },
        mutationFn: (input: CreateTransaction) => {
            requireActiveAccount(userId);
            return transactionApi.create(input);
        },
        onSuccess: () => queryClient.invalidateQueries({ queryKey: ["transactions", userId] }),
    });
}

export function useDeleteTransaction() {
    const userId = useAuthStore((s) => s.session?.userId);
    const queryClient = useQueryClient();
    return useMutation({
        mutationKey: ["transactions", userId, "delete"],
        meta: { logOperation: "transaction.delete" },
        mutationFn: (id: number) => {
            requireActiveAccount(userId);
            return transactionApi.delete(id);
        },
        onSuccess: () => queryClient.invalidateQueries({ queryKey: ["transactions", userId] }),
    });
}
