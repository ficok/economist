import { useForm } from "react-hook-form"
import { emptySearchPersonsParams, type SearchPersonsParams, searchPersonsParamsSchema } from "@/features/persons/types"
import { zodResolver } from "@hookform/resolvers/zod"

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
            <input {...register("name")} />
            <input {...register("surname")} />
            <button type="submit">Search</button>
            <button type="submit" onClick={() => reset(emptySearchPersonsParams)}>Clear</button>
        </form>
    );
}