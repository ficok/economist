import { Alert, Group, Paper, Stack, Text } from "@mantine/core";
import { useTransactionBalance } from "../hooks";
import { displayTransactionDate } from "../types";

export function TransactionBalance({ asOf }: { asOf: string }) {
    const balance = useTransactionBalance(asOf);
    if (balance.isPending) return <Text role="status">Loading balance…</Text>;
    if (balance.isError) return <Alert color="red" role="alert">Could not load the current balance.</Alert>;

    const { currencies, total_rsd, rates } = balance.data;
    const rateDates = rates?.map(({ currency, date }) => `${currency} ${displayTransactionDate(date)}`);

    return (
        <Paper withBorder p="md" component="section" aria-label="Current balance">
            <Stack gap="xs">
                <Group gap="xl" align="baseline" wrap="nowrap" style={{ overflowX: "auto", whiteSpace: "nowrap" }}>
                    <Text fw={600} size="md" c="var(--mantine-primary-color-filled)">
                        Balance: {total_rsd === null ? "unavailable" : `RSD ${total_rsd}`}
                    </Text>
                    <Text>RSD: {currencies.rsd}</Text>
                    <Text>EUR: {currencies.eur}</Text>
                    <Text>USD: {currencies.usd}</Text>
                </Group>
                {total_rsd === null && <Text size="sm" c="dimmed">Exchange rates are currently unavailable.</Text>}
                {rateDates && rateDates.length > 0 && (
                    <Text size="sm" c="dimmed">NBS middle rates · {rateDates.join(" · ")}</Text>
                )}
            </Stack>
        </Paper>
    );
}
