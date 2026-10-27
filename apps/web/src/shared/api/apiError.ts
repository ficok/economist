export interface ApiErrorBody {
    code: string;
    message: string;
}

export class ApiError extends Error {
    public readonly status: number;
    public readonly code: string;
    constructor(
        status: number,
        code: string,
        message: string,
    ) {
        super(message);
        this.name = "ApiError";
        this.status = status;
        this.code = code;
    }
}

export function isApiError(value: unknown): value is ApiError {
    return value instanceof ApiError;
}