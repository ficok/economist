import { Select, Text } from "@mantine/core";
import { useState } from "react";
import { usePersons } from "@/features/person/hooks";
import { useTransactionSources } from "../hooks";
import { sourceNameLimit, type SourceSelection } from "../types";

function sourceOptionValue(source: SourceSelection): string {
    return "person_id" in source ? `person:${source.person_id}` : `name:${source.name}`;
}

export function TransactionSourceField({ value, onChange }: {
    value: SourceSelection | null;
    onChange: (source: SourceSelection | null) => void;
}) {
    const sources = useTransactionSources();
    const persons = usePersons();
    const [search, setSearch] = useState("");
    const selectedValue = value === null ? null : sourceOptionValue(value);

    const saved = (sources.data ?? []).map((source) => ({
        value: sourceOptionValue(source.person_id === null ? { name: source.name } : { person_id: source.person_id }),
        label: source.name,
    }));
    if (value && "name" in value && !saved.some((option) => option.value === selectedValue)) {
        saved.push({ value: sourceOptionValue(value), label: value.name });
    }
    const savedValues = new Set(saved.map((option) => option.value));
    const people = (persons.data ?? []).map((person) => ({
        value: sourceOptionValue({ person_id: person.id }),
        label: `${person.name} ${person.surname}`,
        detail: person.email || person.phone || `Person #${person.id}`,
    }));
    const personDetails = new Map(people.map((option) => [option.value, option.detail]));

    const name = search.trim();
    const tooLong = Array.from(name).length > sourceNameLimit;
    const hasName = saved.some((option) => option.value.startsWith("name:") && option.label.toLowerCase() === name.toLowerCase());
    const newOption = name && !tooLong && !name.includes("\0") && !hasName
        ? { value: sourceOptionValue({ name }), label: name }
        : undefined;
    const options = [
        { group: "Saved sources", items: saved },
        { group: "People", items: people.filter((option) => !savedValues.has(option.value)) },
    ].filter(({ items }) => items.length > 0);

    return (
        <Select
            label="Source"
            placeholder="Select a source or type a new name"
            description={sources.isError || persons.isError ? "Some source options could not be loaded. You can still enter a name." : undefined}
            searchable
            clearable
            allowDeselect={false}
            selectFirstOptionOnChange
            loading={sources.isFetching || persons.isFetching}
            nothingFoundMessage={tooLong ? `Use up to ${sourceNameLimit} characters` : "No matching sources"}
            data={newOption ? [...options, newOption] : options}
            value={selectedValue}
            onChange={(picked) => {
                if (picked === null) {
                    onChange(null);
                } else if (picked.startsWith("person:")) {
                    onChange({ person_id: Number(picked.slice("person:".length)) });
                } else {
                    onChange({ name: picked.slice("name:".length) });
                }
            }}
            searchValue={search}
            onSearchChange={setSearch}
            renderOption={({ option }) => {
                if (option.value === newOption?.value) return `Add “${option.label}” as a standalone source`;
                const detail = personDetails.get(option.value) ?? (option.value.startsWith("person:") ? "Person" : "Standalone");
                return <span>{option.label} <Text component="span" size="xs" c="dimmed">{detail}</Text></span>;
            }}
        />
    );
}
