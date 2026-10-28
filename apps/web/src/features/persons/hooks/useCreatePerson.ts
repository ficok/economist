import { useMutation, useQueryClient } from "@tanstack/react-query";
import { createPerson } from "../api/personsApi";

export function useCreatePerson() {
    const queryClient = useQueryClient();

    return useMutation({
        mutationFn: createPerson,
        onSuccess: async () => {
            await queryClient.invalidateQueries({
                queryKey: ["persons"]
            });
        },
    });
}