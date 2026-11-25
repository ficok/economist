import { usePersons, useDeletePerson } from "@/features/persons/hooks"
import { PersonsSearchParams } from "./PersonSearchParamsForm"
import { emptySearchPersonsParams, type SearchPersonsParams } from "@/features/persons/types";
import { useState } from "react";
import { modals } from "@mantine/modals";
import { Text, Button } from "@mantine/core";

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
                <table>
                    {
                        persons.map((person) => (
                            <tr>
                                <th></th>
                            </tr>
                        ))
                    }
                </table>
                // <ul>
                //     {
                //         persons.map((person) => (
                //             <li key={person.id}>
                //                 {person.name} {person.surname}{" "}
                //                 <Button
                //                     type="button"
                //                     variant="outline"
                //                     size="compact-xs"
                //                     disabled={deleteMutation.isPending}
                //                     onClick={() => {
                //                         modals.openConfirmModal({
                //                             title: "Delete person",
                //                             children: <Text size="sm">Delete {person.name} {person.surname}? This cannot be undone.</Text>,
                //                             labels: { confirm: "Delete", cancel: "Cancel" },
                //                             confirmProps: { color: "red" },
                //                             onConfirm: () => deleteMutation.mutate(person.id),
                //                         });
                //                     }}
                //                 >Delete</Button>
                //             </li>
                //         ))
                //     }
                // </ul>
            )}
            {deleteMutation.isError && (<p role="alert">Failed to delete person: {deleteMutation.error.message}</p>)}
        </main>
    )
}