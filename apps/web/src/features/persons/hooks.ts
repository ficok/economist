import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { personApi } from "./api";

export function usePersons() {
    return useQuery({
        queryKey: ["persons"],
        queryFn: () => personApi.search,
    });
}

export function useDeletePerson() {
    const queryClient = useQueryClient();

    return useMutation({
        mutationFn: personApi.delete,
        onSuccess: async () => {
            await queryClient.invalidateQueries({
                queryKey: ["persons"],
            });
        },
    });
}

export function useCreatePerson() {
    const queryClient = useQueryClient();

    return useMutation({
        mutationFn: personApi.create,
        onSuccess: async () => {
            await queryClient.invalidateQueries({
                queryKey: ["persons"]
            });
        },
    });
}