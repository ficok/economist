import { apiClient } from "../../../shared/api/apiClient";

import type {
    CreatePersonInput,
    CreatePersonResponse,
    Person,
} from "../types";

export interface SearchPersonsParams {
    name?: string;
    surname?: string;
    page?: number;
    page_size?: number;
}

export function searchPersons(
    params: SearchPersonsParams = {},
): Promise<Person[]> {
    // const query = new URLSearchParams();

    // if (params.name) query.set("name", params.name);
    // if (params.surname) query.set("surname", params.surname);
    // if (params.page !== undefined) {
    //     query.set("page", String(params.page));
    // }
    // if (params.page_size !== undefined) {
    //     query.set("page_size", String(params.page_size));
    // }

    // const suffix = query.size > 0 ? `?${query.toString()}` : "";

    return apiClient.post<Person[]>(`/api/persons/search`, params);
}

export function createPerson(
    input: CreatePersonInput,
): Promise<CreatePersonResponse> {
    return apiClient.post<CreatePersonResponse>("/api/persons", input);
}

export function deletePerson(id: number): Promise<void> {
    return apiClient.delete(`/api/persons/${id}`);
}