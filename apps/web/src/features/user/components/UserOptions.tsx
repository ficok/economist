import { modals } from "@mantine/modals";
import { CreateUserForm } from "@/features/user/components/CreateUserForm";
import { Button } from "@mantine/core";

export function UserOptions() {
    return (
        <section>
            <Button
                type="button"
                onClick={() => {
                    const id = modals.open({
                        title: "Add user",
                        children: <CreateUserForm onDone={() => modals.close(id)}/>
                    });
                }}>
                    Create user
                </Button>
        </section>
    )
}