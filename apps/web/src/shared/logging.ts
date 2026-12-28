const clientIdKey = "economist.logClientId";
const correlationId = /^[0-9a-f]{32}$/;

export function newCorrelationId() {
    return Array.from(crypto.getRandomValues(new Uint8Array(16)), (byte) =>
        byte.toString(16).padStart(2, "0"),
    ).join("");
}

export function isCorrelationId(value: unknown): value is string {
    return typeof value === "string" && correlationId.test(value);
}

function getClientId() {
    const generated = newCorrelationId();
    try {
        const saved = sessionStorage.getItem(clientIdKey);
        if (isCorrelationId(saved)) return saved;

        sessionStorage.setItem(clientIdKey, generated);
    } catch {
        // Keep a client ID in memory if the browser blocks storage.
    }
    return generated;
}

export const clientId = getClientId();

type LogLevel = "info" | "warn" | "error";
type LogFields = Record<string, string | number | undefined>;

export function logEvent(
    level: LogLevel,
    component: string,
    operation: string,
    outcome: string,
    fields: LogFields = {},
) {
    console[level]({
        time: new Date().toISOString(),
        level: level.toUpperCase(),
        component,
        operation,
        outcome,
        client_id: clientId,
        ...fields,
    });
}
