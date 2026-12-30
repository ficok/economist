import { Select, Text } from "@mantine/core";
import { usePersons } from "@/features/person/hooks";

export function TransactionDebtField({ value, onChange }: {
    value: number | null;
    onChange: (personId: number | null) => void;
}) {
    const persons = usePersons();
    const options = (persons.data ?? []).map((person) => ({
        value: String(person.id),
        label: `${person.name} ${person.surname}`,
        detail: person.email || person.phone || `Person #${person.id}`,
    }));
    const details = new Map(options.map((option) => [option.value, option.detail]));

    return (
        <Select
            label="Debt person"
            placeholder="Select a person"
            searchable
            clearable
            loading={persons.isFetching}
            description={persons.isError ? "Could not load people." : undefined}
            nothingFoundMessage="No matching people"
            data={options}
            value={value === null ? null : String(value)}
            onChange={(picked) => onChange(picked === null ? null : Number(picked))}
            renderOption={({ option }) => (
                <span>{option.label} <Text component="span" size="xs" c="dimmed">{details.get(option.value)}</Text></span>
            )}
        />
    );
}
