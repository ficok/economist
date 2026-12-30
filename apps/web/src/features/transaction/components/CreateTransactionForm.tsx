import { Alert, NativeSelect, TextInput } from "@mantine/core";
import { Form } from "@/shared/components/form";
import { Controller } from "react-hook-form";
import { isAxiosError } from "axios";
import { useCreateTransaction } from "../hooks";
import { TransactionCategoriesField } from "./TransactionCategoriesField";
import { TransactionDebtField } from "./TransactionDebtField";
import { TransactionSourceField } from "./TransactionSourceField";
import {
    createTransactionSchema,
    currencyOptions,
    expenseType,
    incomeType,
    selectId,
    transactionTypeOptions,
    type CreateTransaction,
} from "../types";

export function CreateTransactionForm({ onDone }: { onDone: () => void }) {
    const create = useCreateTransaction();
    const response = isAxiosError(create.error) ? create.error.response : undefined;
    const createError = response?.status === 400 && typeof response.data === "string"
        ? response.data
        : "Could not create transaction.";

    function onSubmit(values: CreateTransaction) {
        if (!create.isPending) {
            create.mutate({
                ...values,
                source: values.source ?? undefined,
                debt_person_id: values.debt_person_id ?? undefined,
            }, { onSuccess: onDone });
        }
    }

    return (
        <Form
            schema={createTransactionSchema}
            mainButtonText={create.isPending ? "Creating…" : "Create"}
            direction="column"
            onSearch={onSubmit}
        >
            {({ control, register, setValue, watch, formState: { errors } }) => (
                <>
                    <NativeSelect
                        label="Type"
                        data={[{ value: "", label: "Select type" }, ...transactionTypeOptions]}
                        withAsterisk
                        error={errors.type_id?.message}
                        {...register("type_id", {
                            setValueAs: selectId,
                            onChange: () => {
                                setValue("category_names", []);
                                setValue("source", null);
                            },
                        })}
                    />
                    {watch("type_id") === expenseType && (
                        <Controller
                            control={control}
                            name="category_names"
                            render={({ field }) => (
                                <TransactionCategoriesField value={field.value ?? []} onChange={field.onChange} />
                            )}
                        />
                    )}
                    {watch("type_id") === incomeType && (
                        <Controller
                            control={control}
                            name="source"
                            render={({ field }) => (
                                <TransactionSourceField value={field.value ?? null} onChange={field.onChange} />
                            )}
                        />
                    )}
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
                        type="date"
                        min="0001-01-01"
                        max="9999-12-31"
                        withAsterisk
                        error={errors.date?.message}
                        {...register("date")}
                    />
                    <Controller
                        control={control}
                        name="debt_person_id"
                        render={({ field }) => (
                            <TransactionDebtField value={field.value ?? null} onChange={field.onChange} />
                        )}
                    />
                    {create.isError && <Alert color="red" role="alert">{createError}</Alert>}
                </>
            )}
        </Form>
    );
}
