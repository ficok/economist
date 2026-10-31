import { usePersons, useDeletePerson } from "@/features/persons/hooks"
import type React from "react";
import { PersonsSearchParams } from "./PersonSearchParamsForm"
import { emptySearchPersonsParams, type SearchPersonsParams } from "@/features/persons/types";
import { useState } from "react";

export function PersonsTable() {
    const deleteMutation = useDeletePerson();

    const [params, setParams] = useState<SearchPersonsParams>(emptySearchPersonsParams);

    const {
        data: persons,
        isPending,
        isError,
        error,
    } = usePersons(params);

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
                <p role="alert">Failed to load persons: {error.message}</p>
            </main>
        )
    }

    return (
        <main>
            <h1>Persons</h1>
            <PersonsSearchParams initial={params} onSearch={setParams} />
            {persons.length === 0 ? (
                <p>No persons found.</p>   
            ) : (
                <ul>
                    {
                        persons.map((person) => (
                            <li key={person.id}>
                                {person.name} {person.surname}{" "}
                                <button
                                    type="button"
                                    disabled={deleteMutation.isPending}
                                    onClick={() => {
                                        const confirmed = window.confirm(`Delete ${person.name} ${person.surname}?`);
                                        if (confirmed) deleteMutation.mutate(person.id);
                                    }}
                                >Delete</button>
                            </li>
                        ))
                    }
                </ul>
            )}
            {deleteMutation.isError && (<p role="alert">Failed to delete person: {deleteMutation.error.message}</p>)}
        </main>
    )
}