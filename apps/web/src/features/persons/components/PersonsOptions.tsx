import { modals } from "@mantine/modals";
import { CreatePersonForm } from "@/features/persons/components/CreatePersonForm";
import { Button } from "@mantine/core";

export function PersonsOptions() {
    return (
        <section>
            <Button
                type="button"
                onClick={() => {
                    const id = modals.open({
                        title: "Add person",
                        children: <CreatePersonForm onDone={() => modals.close(id)} />
                    });
                }}>
                    Create person
            </Button>
        </section>
    );
}