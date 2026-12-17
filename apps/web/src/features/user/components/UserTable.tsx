import { useState } from "react";
import { DataTable, useDataTableColumns, type DataTableSortStatus } from "mantine-datatable";
import { useUsers, useDeleteUser } from "@/features/user/hooks";
import { emptySearchUsersParams, type User, type SearchUsersParams } from "@/features/user/types";
import { UserSearchParams } from "@/features/user/components/UserSearchParamsForm";
import { ActionIcon, Text } from "@mantine/core";
import { modals } from "@mantine/modals";
import { IconTrash } from "@tabler/icons-react";

const COLUMNS_KEY = "users-table";

export function UserTable() {
    const [page, setPage] = useState(1);
    const [sortStatus, setSortStatus]
        = useState<DataTableSortStatus<User>>({ columnAccessor: 'username', direction: 'asc' });
    const [params, setParams] = useState<SearchUsersParams>(emptySearchUsersParams);
    
    const deleteMutation = useDeleteUser();
    
    const { data, isFetching } = useUsers(params);
    
    const { effectiveColumns } = useDataTableColumns<User>({
        key: COLUMNS_KEY,
        columns: [
            { accessor: "username", title: "Username", sortable: true, toggleable: false },
            { accessor: "email", title: "Email", sortable: true, toggleable: true },
            { accessor: "phone", title: "Phone", sortable: false, toggleable: true },
            { accessor: "active", title: "Active", sortable: true, toggleable: true, render: (u) => (u.active ? "Yes" : "No") },
            {
                accessor: "deactivate",
                title: "",
                textAlign: "right",
                width: 60,
                render: (user) => (
                    <ActionIcon
                        color="red" variant="subtle"
                        onClick={() => {
                            modals.openConfirmModal({
                                title: "Deactivate account",
                                children: <Text size="sm">Deactivate {user.username}?</Text>,
                                labels: { confirm: "Deactivate", cancel: "Cancel" },
                                confirmProps: { color: "red" },
                                onConfirm: () => deleteMutation.mutate(user.id)
                            })
                        }}
                    >
                        <IconTrash size={16}/>
                    </ActionIcon>
                )
            }
        ]
    });
    
    return (
        <>
            <UserSearchParams initial={params} onSearch={setParams} />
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
    )
}