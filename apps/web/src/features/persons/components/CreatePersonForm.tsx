import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod"
import { createPersonSchema, type CreatePerson } from "../types";
import { useCreatePerson } from "../hooks";
import { Button, TextInput } from "@mantine/core";

type CreatePersonFormProps = { onDone: () => void; }

export function CreatePersonForm({ onDone }: CreatePersonFormProps) {
    const mutation = useCreatePerson();

    const {
        register,
        handleSubmit,
        reset,
        formState: { errors, isSubmitting },
    } = useForm<CreatePerson>({
        resolver: zodResolver(createPersonSchema),
        defaultValues: {
            name: "",
            surname: "",
        },
    });

    async function onSubmit(values: CreatePerson) {
        try {
            await mutation.mutateAsync(values, { onSuccess: onDone });
            reset();
        } catch {
            // mutation error displayed below
        }
    }

    return (
        <section>
            <h2> Add person </h2>
            <form onSubmit={handleSubmit(onSubmit)} noValidate>
                <TextInput
                    label="Name"
                    placeholder="Enter the first name"
                    withAsterisk
                    {...register("name")} />
                {errors.name && (
                    <p role="alert">{errors.name.message}</p>
                )}
                {/* <div>
                    <label htmlFor="person-name">Name</label>
                    <input
                        id="person-name"
                        autoComplete="given-name"
                        {...register("name")}
                    />
                    {errors.name && (
                        <p role="alert">{errors.name.message}</p>
                    )}
                </div> */}
                <TextInput
                    label="Surname"
                    placeholder="Enter the surname"
                    withAsterisk
                    {...register("surname")} />
                {errors.surname && (
                    <p role="alert">{errors.surname.message}</p>
                )}
                {/* <div>
                    <label htmlFor="person-surname">Surname</label>
                    <input
                        id="person-surname"
                        autoComplete="family-name"
                        {...register("surname")}
                    />
                    {errors.surname && (
                        <p role="alert">{errors.surname.message}</p>
                    )}
                </div> */}

                {mutation.isError && (
                    <p role="alert">Failed to add person: {mutation.error.message}</p>
                )}
                {mutation.isSuccess && (
                    <p role="status">Person added successfully</p>
                )}
                <Button
                    type="submit"
                    disabled={isSubmitting || mutation.isPending}
                >{mutation.isPending ? "Adding..." : "Add person"}</Button>
            </form>
        </section>
    );
}