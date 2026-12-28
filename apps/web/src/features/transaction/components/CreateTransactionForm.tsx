import { Alert, NativeSelect, TextInput } from "@mantine/core";
import { Form } from "@/shared/components/form";
import { useCreateTransaction } from "../hooks";
import {
    createTransactionSchema,
    currencyOptions,
    selectId,
    transactionDateToISO,
    transactionTypeOptions,
    type CreateTransaction,
} from "../types";

export function CreateTransactionForm({ onDone }: { onDone: () => void }) {
    const create = useCreateTransaction();

    function onSubmit(values: CreateTransaction) {
        const date = transactionDateToISO(values.date);
        if (date && !create.isPending) {
            create.mutate({ ...values, date }, { onSuccess: onDone });
        }
    }

    return (
        <Form
            schema={createTransactionSchema}
            mainButtonText={create.isPending ? "Creating…" : "Create"}
            direction="column"
            onSearch={onSubmit}
        >
            {({ register, formState: { errors } }) => (
                <>
                    <NativeSelect
                        label="Type"
                        data={[{ value: "", label: "Select type" }, ...transactionTypeOptions]}
                        withAsterisk
                        error={errors.type_id?.message}
                        {...register("type_id", { setValueAs: selectId })}
                    />
                    <NativeSelect
                        label="Currency"
                        data={[{ value: "", label: "Select currency" }, ...currencyOptions]}
                        withAsterisk
                        error={errors.currency_id?.message}
                        {...register("currency_id", { setValueAs: selectId })}
                    />
                    <TextInput
                        label="Amount"
                        inputMode="decimal"
                        withAsterisk
                        error={errors.value?.message}
                        {...register("value")}
                    />
                    <TextInput
                        label="Transaction date"
                        placeholder="dd/mm/yyyy"
                        withAsterisk
                        error={errors.date?.message}
                        {...register("date")}
                    />
                    {create.isError && <Alert color="red" role="alert">Could not create transaction.</Alert>}
                </>
            )}
        </Form>
    );
}
