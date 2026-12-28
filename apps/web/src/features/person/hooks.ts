import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { personApi } from "./api";
import { emptySearchPersonsParams, type SearchPersonsParams } from "@/features/person/types"


export function usePersons(params: SearchPersonsParams = emptySearchPersonsParams) {
    return useQuery({
        queryKey: ["persons", "search", params],
        meta: { logOperation: "person.search" },
        queryFn: () => personApi.search(params)
    })
}

export function useDeletePerson() {
    const queryClient = useQueryClient();

    return useMutation({
        meta: { logOperation: "person.delete" },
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
        meta: { logOperation: "person.create" },
        mutationFn: personApi.create,
        onSuccess: async () => {
            await queryClient.invalidateQueries({
                queryKey: ["persons"]
            });
        },
    });
}