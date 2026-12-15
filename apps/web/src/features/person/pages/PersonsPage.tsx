import { PersonTable } from "@/features/person/components/PersonTable";
import { PersonOptions } from "@/features/person/components/PersonOptions"
import { Card } from "@/shared/components/card";

export function PersonsPage() {
    return (
        <main>
            <Card>
                <PersonOptions />
                <PersonTable />
            </Card>
        </main>
    )
}
