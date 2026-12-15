import { client } from "@/shared/http/client";

import type {
    CreatePerson,
    Person,
    SearchPersonsParams,
} from "./types";

export const personApi = {
    search: (params: SearchPersonsParams) =>
        client.post<Person[]>("/persons/search", params).then((r) => r.data),

    create: (input: CreatePerson) =>
        client.post<number>("/persons", input).then((r) => r.data),

    delete: (id: number) =>
        client.delete(`/persons/${id}`).then(() => undefined)
}