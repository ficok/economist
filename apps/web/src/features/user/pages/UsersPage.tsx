import { Card } from "@/shared/components/card"
import { UserOptions } from "@/features/user/components/UserOptions";
import { UserTable } from "@/features/user/components/UserTable";

export function UsersPage() {
    return (
        <main>
            <Card>
                <UserOptions />
                <UserTable />
            </Card>
        </main>
    )
}