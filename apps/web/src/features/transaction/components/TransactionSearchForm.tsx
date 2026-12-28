import { NativeSelect, TextInput } from "@mantine/core";
import { Form } from "@/shared/components/form";
import {
    currencyOptions,
    searchTransactionsSchema,
    selectId,
    transactionTypeOptions,
    type SearchTransactionsParams,
} from "../types";

export function TransactionSearchForm({ onSearch }: {
    onSearch: (params: SearchTransactionsParams) => void;
}) {
    return (
        <Form
            schema={searchTransactionsSchema}
            mainButtonText="Search"
            onSearch={(values) => onSearch({
                ...values,
                date_from: values.date_from || undefined,
                date_to: values.date_to || undefined,
            })}
        >
            {({ register, formState: { errors } }) => (
                <>
                    <NativeSelect
                        label="Type"
                        data={[{ value: "", label: "All types" }, ...transactionTypeOptions]}
                        error={errors.type_id?.message}
                        {...register("type_id", { setValueAs: selectId })}
                    />
                    <NativeSelect
                        label="Currency"
                        data={[{ value: "", label: "All currencies" }, ...currencyOptions]}
                        error={errors.currency_id?.message}
                        {...register("currency_id", { setValueAs: selectId })}
                    />
                    <TextInput
                        label="From"
                        type="date"
                        error={errors.date_from?.message}
                        {...register("date_from")}
                    />
                    <TextInput
                        label="To"
                        type="date"
                        error={errors.date_to?.message}
                        {...register("date_to")}
                    />
                </>
            )}
        </Form>
    );
}
