import { useState } from "react";
import { DataTable, useDataTableColumns, type DataTableSortStatus } from "mantine-datatable";
import { emptySearchPersonsParams, type Person, type SearchPersonsParams } from "../types";
import { useDeletePerson, usePersons } from "../hooks";
import { PersonsSearchParams } from "./PersonSearchParamsForm";
import { ActionIcon, Text } from "@mantine/core";
import { modals } from "@mantine/modals";
import { IconTrash } from "@tabler/icons-react";

const COLUMNS_KEY = 'persons-table';

export function PersonsTable() {
    const [page, setPage] = useState(1);
    const [sortStatus, setSortStatus] =
    useState<DataTableSortStatus<Person>>({ columnAccessor: 'surname', direction: 'asc' });
    const [params, setParams] = useState<SearchPersonsParams>(emptySearchPersonsParams);

    const { data, isFetching } = usePersons(params);
    const deleteMutation = useDeletePerson();

    const { effectiveColumns } = useDataTableColumns<Person>({
        key: COLUMNS_KEY,
        columns: [
        { accessor: 'name', title: 'Name', sortable: true, toggleable: true },
        { accessor: 'surname',  title: 'Surname',  sortable: true, toggleable: true },
        { accessor: 'email', title: "Email", sortable: true, toggleable: true },
        { accessor: 'phone', title: "Phone", sortable: false,  toggleable: true },
        {
            accessor: "delete",
            title:"",
            textAlign: "right",
            width: 60,
            render: (person) => (
                <ActionIcon
                    color="red" variant="subtle"
                    onClick={() => {
                        modals.openConfirmModal({
                            title: "Delete person",
                            children: <Text size="sm">Delete {person.name} {person.surname}?</Text>,
                            labels: { confirm: "Delete", cancel: "Cancel" },
                            confirmProps: { color: "red" },
                            onConfirm: () => deleteMutation.mutate(person.id),
                        });
                    }}>
                    <IconTrash size={16}/>
                </ActionIcon>
            ),
        }
        // ...
        ],
    });

    return (
        <>
            <PersonsSearchParams initial={params} onSearch={setParams} />
            <DataTable
            records={data ?? []}
            columns={effectiveColumns}
            storeColumnsKey={COLUMNS_KEY}
            totalRecords={data?.length}
            recordsPerPage={20}
            page={page}
            onPageChange={setPage}
            sortStatus={sortStatus}
            onSortStatusChange={(s) => { setSortStatus(s); setPage(1); }}
            fetching={isFetching}
            />
        </>
    );
}