import { PersonForm } from "../components/PersonForm"

import { usePersons } from "../hooks/usePersons";
import { useDeletePerson } from "../hooks/useDeletePerson"

export function PersonsPage() {
    const {
        data: persons,
        isPending,
        isError,
        error,
    } = usePersons();

    const deleteMutation = useDeletePerson();

    if (isPending) {
        return (
            <main>
                <h1>Persons</h1>
                <p>Loading persons...</p>
            </main>
        );
    }

    if (isError) {
        return (
            <main>
                <h1>Persons</h1>
                <p role="alert">
                    Failed to load persons: {error.message}
                </p>
            </main>
        );
    }

    return (
        <main>
            <h1>Persons</h1>
            <PersonForm />
            {persons.length === 0 ? (
                <p>No persons found.</p>
            ) : (
                <ul>
                    {persons.map((person) => (
                        <li key={person.id}>
                            {person.name} {person.surname}{" "}
                            <button
                                type="button"
                                disabled={deleteMutation.isPending}
                                onClick={() => {
                                    const confirmed = window.confirm(
                                        `Delete ${person.name} ${person.surname}?`,
                                    );

                                    if (confirmed) {
                                        deleteMutation.mutate(person.id);
                                    }
                                }}
                            >Delete</button>
                        </li>
                    ))}
                </ul>
            )}
            {deleteMutation.isError && (
                <p role="alert">Failed to delete person: {deleteMutation.error.message}</p>
            )}
        </main>
    );
}
