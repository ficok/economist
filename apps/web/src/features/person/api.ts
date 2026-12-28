import { client } from "@/shared/http/client";

import type {
    CreatePerson,
    Person,
    SearchPersonsParams,
} from "./types";

export const personApi = {
    search: (params: SearchPersonsParams) =>
        client.post<Person[]>("/persons/search", params, { logOperation: "person.search" }).then((r) => r.data),

    create: (input: CreatePerson) =>
        client.post<number>("/persons", input, { logOperation: "person.create" }).then((r) => r.data),

    delete: (id: number) =>
        client.delete(`/persons/${id}`, { logOperation: "person.delete" }).then(() => undefined)
}