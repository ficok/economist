import { emptySearchPersonsParams, type SearchPersonsParams, searchPersonsParamsSchema } from "@/features/person/types";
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
                </>
            )}
        </Form>
    );
}