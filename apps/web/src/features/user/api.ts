import { client } from "@/shared/http/client";

import type {
    CreateUser,
    User,
    SearchUsersParams,
} from "@/features/user/types";

export const userApi = {
    search: (params: SearchUsersParams) =>
        client.post<User[]>("/users/search", params, { logOperation: "user.search" }).then((r) => r.data),
    create: (input: CreateUser) =>
        client.post<number>("/users", input, { logOperation: "user.create" }).then((r) => r.data),
    delete: (id: number) =>
        client.delete(`/users/${id}`, { logOperation: "user.delete" }).then(() => undefined)
}