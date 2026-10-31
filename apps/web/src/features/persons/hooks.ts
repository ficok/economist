import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { personApi } from "./api";
import { emptySearchPersonsParams, type SearchPersonsParams } from "@/features/persons/types"


export function usePersons(params: SearchPersonsParams = emptySearchPersonsParams) {
    return useQuery({
        queryKey: ["persons", "search", params],
        queryFn: () => personApi.search(params)
    })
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