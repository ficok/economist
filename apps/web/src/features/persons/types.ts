export interface Person {
    id: number;
    name: string;
    surname: string;
    created_at: string;
}

export interface CreatePersonInput {
    name: string;
    surname: string;
}

export interface CreatePersonResponse {
    id: number;
    name: string;
    surname: string;
}

export interface SearchPersonsParams {
    name?: string;
    surname?: string;
    page?: number;
    page_size?: number;
}
