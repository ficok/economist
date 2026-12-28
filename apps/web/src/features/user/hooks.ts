import { useQuery, useMutation, useQueryClient} from "@tanstack/react-query";
import { userApi } from "@/features/user/api";
import { emptySearchUsersParams, type SearchUsersParams } from "@/features/user/types";

export function useUsers(params: SearchUsersParams = emptySearchUsersParams) {
    return useQuery({
        queryKey: ["users", "search", params],
        meta: { logOperation: "user.search" },
        queryFn: () => userApi.search(params)
    });
}

export function useDeleteUser() {
    const queryClient = useQueryClient();
    
    return useMutation({
        meta: { logOperation: "user.delete" },
        mutationFn: userApi.delete,
        onSuccess: async () => {
            await queryClient.invalidateQueries({
                queryKey: ["users"],
            });
        }
    });
}

export function useCreateUser() {
    const queryClient = useQueryClient();
    
    return useMutation({
        meta: { logOperation: "user.create" },
        mutationFn: userApi.create,
        onSuccess: async () => {
            await queryClient.invalidateQueries({
                queryKey: ["users"],
            });
        }
    });
}