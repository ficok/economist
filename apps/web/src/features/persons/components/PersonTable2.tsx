import { useState } from "react";
import { DataTable, useDataTableColumns, type DataTableSortStatus } from "mantine-datatable";
import { emptySearchPersonsParams, type Person, type SearchPersonsParams } from "../types";
import { usePersons } from "../hooks";
import { PersonsSearchParams } from "./PersonSearchParamsForm";

const COLUMNS_KEY = 'persons-table';

export function PersonsTable() {
    const [page, setPage] = useState(1);
    const [sortStatus, setSortStatus] =
    useState<DataTableSortStatus<Person>>({ columnAccessor: 'lastName', direction: 'asc' });
    const [params, setParams] = useState<SearchPersonsParams>(emptySearchPersonsParams);

    const { data, isFetching } = usePersons(params);

    const { effectiveColumns } = useDataTableColumns<Person>({
        key: COLUMNS_KEY,
        columns: [
        { accessor: 'name', title: 'Name', sortable: true, toggleable: true },
        { accessor: 'surname',  title: 'Surname',  sortable: true, toggleable: true },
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