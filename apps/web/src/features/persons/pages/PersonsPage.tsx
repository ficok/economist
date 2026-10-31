import { PersonsTable } from "@/features/persons/components/PersonTable";
import { PersonsOptions } from "@/features/persons/components/PersonsOptions"

export function PersonsPage() {
    return (
        <main>
            <PersonsOptions />
            <PersonsTable />
        </main>
    )
}
