import { modals } from "@mantine/modals"
import { CreatePersonForm } from "@/features/persons/components/CreatePersonForm"

export function PersonsOptions() {
    return (
        <section>
            <button
                type="button"
                onClick={() => {
                    const id = modals.open({
                        title: "New person",
                        children: <CreatePersonForm onDone={() => modals.close(id)} />
                    });
                }}>
                    Create person
            </button>
        </section>
    );
}