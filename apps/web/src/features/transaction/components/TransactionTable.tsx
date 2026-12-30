import { ActionIcon, Alert, Text } from "@mantine/core";
import { modals } from "@mantine/modals";
import { IconTrash } from "@tabler/icons-react";
import { DataTable } from "mantine-datatable";
import { useDeleteTransaction, useTransactions } from "../hooks";
import { currencyLabels, displayTransactionDate, transactionTypeLabels, type SearchTransactionsParams, type Transaction } from "../types";

export function TransactionTable({ params }: { params: SearchTransactionsParams }) {
    const transactions = useTransactions(params);
    const deletion = useDeleteTransaction();

    function confirmDelete(transaction: Transaction) {
        modals.openConfirmModal({
            title: "Delete transaction",
            children: (
                <Text size="sm">
                    Delete {currencyLabels[transaction.currency_id]} {transaction.value} from {displayTransactionDate(transaction.date)}?
                </Text>
            ),
            labels: { confirm: "Delete", cancel: "Cancel" },
            confirmProps: { color: "red" },
            onConfirm: () => deletion.mutate(transaction.id),
        });
    }

    return (
        <>
            {transactions.isError && <Alert color="red" role="alert">Could not load transactions.</Alert>}
            {deletion.isError && <Alert color="red" role="alert">Could not delete transaction.</Alert>}
            <DataTable<Transaction>
                records={transactions.data ?? []}
                fetching={transactions.isFetching}
                noRecordsText={transactions.isError ? "Transactions unavailable" : "No transactions found"}
                columns={[
                    {
                        accessor: "date",
                        title: "Date",
                        render: (transaction) => displayTransactionDate(transaction.date),
                    },
                    {
                        accessor: "type_id",
                        title: "Type",
                        render: (transaction) => transactionTypeLabels[transaction.type_id],
                    },
                    {
                        accessor: "currency_id",
                        title: "Currency",
                        render: (transaction) => currencyLabels[transaction.currency_id],
                    },
                    { accessor: "value", title: "Amount", textAlign: "right" },
                    {
                        accessor: "categories",
                        title: "Categories",
                        render: (transaction) => transaction.categories?.join(", ") ?? "",
                    },
                    { accessor: "source_name", title: "Source", render: (transaction) => transaction.source_name ?? "" },
                    { accessor: "debt_person_name", title: "Debt person", render: (transaction) => transaction.debt_person_name ?? "" },
                    {
                        accessor: "delete",
                        title: "",
                        textAlign: "right",
                        width: 60,
                        render: (transaction) => (
                            <ActionIcon
                                aria-label="Delete transaction"
                                color="red"
                                variant="subtle"
                                disabled={deletion.isPending}
                                onClick={() => confirmDelete(transaction)}
                            >
                                <IconTrash size={16} />
                            </ActionIcon>
                        ),
                    },
                ]}
            />
        </>
    );
}
