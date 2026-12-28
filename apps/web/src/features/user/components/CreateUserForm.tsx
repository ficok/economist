import { useCreateUser } from "@/features/user/hooks";
import { createUserSchema, type CreateUser } from "@/features/user/types";
import { Select, TextInput } from "@mantine/core";
import { Form } from "@/shared/components/form";
import { usePersons } from "@/features/person/hooks";
import { emptySearchPersonsParams } from "@/features/person/types";
import { useMemo } from "react";
import { Controller } from "react-hook-form";

type CreateUserFormProps = { onDone: () => void; }

export function CreateUserForm({ onDone }: CreateUserFormProps) {
    const mutation = useCreateUser();
    const { data } = usePersons({...emptySearchPersonsParams, no_assigned_user: true});
    
    const personSelectData = useMemo(
        () => (data ?? []).map((p) => ({
            value: String(p.id),
            label: `${p.name} ${p.surname}`,
        })),
        [data]
    )
    
    async function onSubmit(values: CreateUser) {
        try {
            await mutation.mutateAsync(values, { onSuccess: onDone });
        } catch {
            // mutation error
        }
    }
    
    return (
        <Form
            schema={createUserSchema}
            mainButtonText="Create"
            direction="column"
            onSearch={onSubmit}
        >
            {({register, control, formState: { errors }}) => (
                <>
                    <TextInput
                        label="Username"
                        placeholder="Enter username"
                        withAsterisk
                        {...register("username")}
                    />
                    <TextInput
                        label="Password"
                        type="password"
                        placeholder="Enter password"
                        withAsterisk
                        {...register("password")}
                    />
                    <TextInput
                        label="Email"
                        placeholder="Enter email"
                        {...register("email")}
                    />
                    <TextInput
                        label="Phone"
                        placeholder="Enter phone"
                        {...register("phone")}
                    />
                    <Controller
                        name="person_id"
                        control={control}
                        render={({ field, fieldState }) => (
                            <Select
                                label="Person"
                                placeholder="Select a person tied to this user"
                                data={personSelectData}
                                value={field.value == null ? null : String(field.value)}
                                onChange={(v) => field.onChange(v === null ? null : Number(v))}
                                onBlur={field.onBlur}
                                error={fieldState.error?.message}
                                searchable
                            />
                        )}
                    />
                        {errors.username && (<p role="alert">{errors.username.message}</p>)}
                        {errors.email && (<p role="alert">{errors.email.message}</p>)}
                        {errors.phone && (<p role="alert">{errors.phone.message}</p>)}
                </>
            )}
        </Form>
    )
}