import { useForm } from "react-hook-form"
import { emptySearchPersonsParams, type SearchPersonsParams, searchPersonsParamsSchema } from "@/features/persons/types";
import { zodResolver } from "@hookform/resolvers/zod";
import { Button, TextInput } from "@mantine/core";

type Props = {
    initial: SearchPersonsParams;
    onSearch: (params: SearchPersonsParams) => void;
};

export function PersonsSearchParams({ initial, onSearch }: Props) {
    const {
        register,
        handleSubmit,
        reset,
    } = useForm<SearchPersonsParams>({
        resolver: zodResolver(searchPersonsParamsSchema),
        defaultValues: initial,
    });

    return (
        <form onSubmit={handleSubmit(onSearch)}>
            <TextInput
                label="Name"
                placeholder="Filter by first name"
                {...register("name")}/>
            
            <TextInput 
                label="Surname"
                placeholder="Filter by surname"
                {...register("surname")}
            />
            <Button type="submit">Search</Button>
            <Button type="submit" onClick={() => reset(emptySearchPersonsParams)}>Clear</Button>
        </form>
    );
}