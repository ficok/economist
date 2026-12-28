import { useState } from "react";
import { Button } from "@mantine/core";
import { modals } from "@mantine/modals";
import { Card } from "@/shared/components/card";
import { CreateTransactionForm } from "../components/CreateTransactionForm";
import { TransactionSearchForm } from "../components/TransactionSearchForm";
import { TransactionTable } from "../components/TransactionTable";
import type { SearchTransactionsParams } from "../types";

export function TransactionsPage() {
    const [params, setParams] = useState<SearchTransactionsParams>({});

    function openCreateForm() {
        const id = modals.open({
            title: "Create transaction",
            children: <CreateTransactionForm onDone={() => modals.close(id)} />,
        });
    }

    return (
        <Card title="Transactions">
            <div>
                <Button onClick={openCreateForm}>Create transaction</Button>
            </div>
            <TransactionSearchForm onSearch={setParams} />
            <TransactionTable params={params} />
        </Card>
    );
}
