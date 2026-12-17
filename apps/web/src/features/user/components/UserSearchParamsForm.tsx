import { emptySearchUsersParams, type SearchUsersParams, searchUsersParamsSchema } from "@/features/user/types";
import { TextInput } from "@mantine/core";
import { Form } from "@/shared/components/form";

type Props = {
    initial: SearchUsersParams;
    onSearch: (params: SearchUsersParams) => void;
};

export function UserSearchParams({ initial, onSearch }: Props) {
    return (
        <Form
            schema={searchUsersParamsSchema}
            initial={initial}
            empty={emptySearchUsersParams}
            onSearch={onSearch}
            mainButtonText="Search"
            showAltButton={true}
            altButtonText={"Clear"}
        >
            {({ register }) => (
                <>
                    <TextInput
                        label="Keyword"
                        placeholder="Username, email or phone"
                        {...register("keyword")}
                    />
                </>
            )}
        </Form>
    )
}