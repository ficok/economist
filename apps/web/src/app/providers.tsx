import { useEffect, type PropsWithChildren } from "react";
import { MutationCache, QueryCache, QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { useAuthStore } from "@/shared/http/authStore";
import { failedRequestFields } from "@/shared/http/client";
import { logEvent } from "@/shared/logging";

function logAction(operation: unknown, error: unknown) {
    if (typeof operation === "string") {
        if (error === null) {
            logEvent("info", "web.data", operation, "ok");
        } else {
            logEvent("warn", "web.data", operation, "failed", failedRequestFields(error));
        }
    }
}

const queryClient = new QueryClient({
    queryCache: new QueryCache({
        onSuccess: (_data, query) => logAction(query.meta?.logOperation, null),
        onError: (error, query) => logAction(query.meta?.logOperation, error),
    }),
    mutationCache: new MutationCache({
        onSettled: (_data, error, _variables, _onMutateResult, mutation) =>
            logAction(mutation.meta?.logOperation, error),
    }),
    defaultOptions: {
        queries: {
            staleTime: 30_000,
            retry: 1,
        },
        mutations: {
            retry: false,
        },
    },
});

export function AppProviders({ children }: PropsWithChildren) {
    useEffect(() => useAuthStore.subscribe((state, previous) => {
        if (previous.session && state.session?.sessionId !== previous.session.sessionId) {
            queryClient.clear();
        }
    }), []);

    return (
        <QueryClientProvider client={queryClient}>
            {children}
        </QueryClientProvider>
    );
}
