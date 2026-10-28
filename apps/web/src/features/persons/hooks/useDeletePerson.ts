import { useMutation, useQueryClient } from "@tanstack/react-query"
import { deletePerson } from "../api/personsApi";

export function useDeletePerson() {
    const queryClient = useQueryClient();

    return useMutation({
        mutationFn: deletePerson,
        onSuccess: async () => {
            await queryClient.invalidateQueries({
                queryKey: ["persons"],
            });
        },
    });
}