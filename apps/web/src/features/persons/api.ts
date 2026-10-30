import { client } from "@/shared/http/client";

import type {
    CreatePersonInput,
    Person,
} from "./types";

export interface SearchPersonsParams {
    name?: string;
    surname?: string;
    page?: number;
    page_size?: number;
}

export const personApi = {
    search: (params: SearchPersonsParams) =>
        client.post<Person[]>("/persons/search", params).then((r) => r.data),

    create: (input: CreatePersonInput) =>
        client.post<number>("/persons", input).then((r) => r.data),

    delete: (id: number) =>
        client.delete(`/persons/${id}`).then(() => undefined)
}