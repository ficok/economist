import { NativeSelect, TextInput } from "@mantine/core";
import { Form } from "@/shared/components/form";
import {
    currencyOptions,
    displayTransactionDate,
    searchTransactionsSchema,
    selectId,
    transactionDateToISO,
    transactionTypeOptions,
    type SearchTransactionsParams,
} from "../types";

export function TransactionSearchForm({ initial, onSearch }: {
    initial: SearchTransactionsParams;
    onSearch: (params: SearchTransactionsParams) => void;
}) {
    return (
        <Form
            schema={searchTransactionsSchema}
            initial={{
                ...initial,
                date_from: initial.date_from ? displayTransactionDate(initial.date_from) : "",
                date_to: initial.date_to ? displayTransactionDate(initial.date_to) : "",
            }}
            mainButtonText="Search"
            onSearch={(values) => onSearch({
                ...values,
                date_from: transactionDateToISO(values.date_from ?? ""),
                date_to: transactionDateToISO(values.date_to ?? ""),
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
                        placeholder="dd/mm/yyyy"
                        error={errors.date_from?.message}
                        {...register("date_from")}
                    />
                    <TextInput
                        label="To"
                        placeholder="dd/mm/yyyy"
                        error={errors.date_to?.message}
                        {...register("date_to")}
                    />
                </>
            )}
        </Form>
    );
}
