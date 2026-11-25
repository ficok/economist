import { PersonsTable } from "@/features/persons/components/PersonTable2";
import { PersonsOptions } from "@/features/persons/components/PersonsOptions"
import { Card } from "@/shared/components/card";

export function PersonsPage() {
    return (
        <main>
            <Card>
                <PersonsOptions />
                <PersonsTable />
            </Card>
        </main>
    )
}
