import { useState } from "react";
import { Button } from "@mantine/core";
import { modals } from "@mantine/modals";
import { Card } from "@/shared/components/card";
import { CreateTransactionForm } from "../components/CreateTransactionForm";
import { TransactionSearchForm } from "../components/TransactionSearchForm";
import { TransactionBalance } from "../components/TransactionBalance";
import { TransactionTable } from "../components/TransactionTable";
import { localTransactionDate, type SearchTransactionsParams } from "../types";

export function TransactionsPage() {
    const today = localTransactionDate();
    const initial = { date_from: `${today.slice(0, 7)}-01`, date_to: today };
    const [params, setParams] = useState<SearchTransactionsParams>(initial);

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
            <TransactionBalance asOf={today} />
            <TransactionSearchForm initial={initial} onSearch={setParams} />
            <TransactionTable params={params} />
        </Card>
    );
}
