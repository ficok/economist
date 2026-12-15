import { emptySearchPersonsParams, type SearchPersonsParams, searchPersonsParamsSchema } from "@/features/persons/types";
import { TextInput} from "@mantine/core";
import { Form } from "@/shared/components/form"

type Props = {
    initial: SearchPersonsParams;
    onSearch: (params: SearchPersonsParams) => void;
};

export function PersonsSearchParams({ initial, onSearch }: Props) {    
    return (
        <Form
            schema={searchPersonsParamsSchema}
            initial={initial}
            empty={emptySearchPersonsParams}
            onSearch={onSearch}
            mainButtonText="Search"
            showAltButton={true}
            altButtonText={"Clear"}
        >
            {({ register }) => (
                <>
                    <TextInput
                        label="Keyword"
                        placeholder="Name, surname or phone"
                        {...register("keyword")}
                    />
                        {/* <TextInput
                            label="Name"
                            placeholder="Filter by name"
                            {...register("name")}
                        />
                        <TextInput
                            label="Surname"
                            placeholder="Filter by surname"
                            {...register("surname")}
                        /> */}
                </>
            )}
        </Form>
    );
}