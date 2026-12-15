import { createPersonSchema, type CreatePerson } from "@/features/persons/types";
import { useCreatePerson } from "@/features/persons/hooks";
import { TextInput } from "@mantine/core";
import { Form } from "@/shared/components/form";

type CreatePersonFormProps = { onDone: () => void; }

export function CreatePersonForm({ onDone }: CreatePersonFormProps) {
    const mutation = useCreatePerson();

    async function onSubmit(values: CreatePerson) {
        try {
            await mutation.mutateAsync(values, { onSuccess: onDone });
            // reset();
        } catch {
            // mutation error displayed below
        }
    }

    return (
        <Form
            schema={createPersonSchema}
            mainButtonText="Create"
            direction="column"
            onSearch={onSubmit}>
            {({ register, formState: { errors } }) => (
                <>
                    <TextInput
                        label="Name"
                        placeholder="Enter the first name"
                        withAsterisk
                        {...register("name")} />
                    {errors.name && (
                        <p role="alert">{errors.name.message}</p>
                    )}
                    <TextInput
                        label="Surname"
                        placeholder="Enter the surname"
                        withAsterisk
                        {...register("surname")} />
                    <TextInput
                        label="Email" placeholder="Enter the email"
                        {...register("email")}
                    />
                    <TextInput
                        label="Phone" placeholder="Enter the phone number"
                        {...register("phone")}
                    />
                    {errors.surname && (
                        <p role="alert">{errors.surname.message}</p>
                    )}
                    {mutation.isError && (
                        <p role="alert">Failed to add person: {mutation.error.message}</p>
                    )}
                    {mutation.isSuccess && (
                        <p role="status">Person added successfully</p>
                    )}
                </>
            )}
        </Form>
    )
}