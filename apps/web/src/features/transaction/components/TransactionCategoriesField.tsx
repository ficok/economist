import { MultiSelect } from "@mantine/core";
import { useState } from "react";
import { useTransactionCategories } from "../hooks";
import { categoryNameLimit } from "../types";

export function TransactionCategoriesField({ value, onChange }: {
    value: string[];
    onChange: (names: string[]) => void;
}) {
    const categories = useTransactionCategories();
    const [search, setSearch] = useState("");
    const name = search.trim();
    const options = new Set([...(categories.data ?? []), ...value]);
    const tooLong = Array.from(name).length > categoryNameLimit;
    const alreadyExists = [...options].some((option) => option.toLowerCase() === name.toLowerCase());
    const newName = name && !tooLong && !name.includes("\0") && !alreadyExists ? name : undefined;
    if (newName) options.add(newName);

    return (
        <MultiSelect
            label="Categories"
            placeholder="Select or add categories"
            description={categories.isError ? "Could not load saved categories. You can still enter a category name." : undefined}
            searchable
            hidePickedOptions
            selectFirstOptionOnChange
            loading={categories.isFetching}
            nothingFoundMessage={tooLong ? `Use up to ${categoryNameLimit} characters` : "No matching categories"}
            data={[...options]}
            value={value}
            onChange={onChange}
            searchValue={search}
            onSearchChange={setSearch}
            renderOption={({ option }) => option.value === newName ? `Add “${newName}”` : option.label}
        />
    );
}
