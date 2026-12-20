import { zodResolver } from "@hookform/resolvers/zod";
import { Button, Flex, Group } from "@mantine/core";
import type { ReactNode } from "react";
import { useForm, type DefaultValues, type FieldValues, type UseFormReturn } from "react-hook-form";
import type { ZodType } from "zod";

type Props<T extends FieldValues> = {
    schema: ZodType<T, T>;
    initial?: T;
    empty?: T;
    mainButtonText: string;
    showAltButton?: boolean;
    altButtonText?: string;
    direction?: "column" | "row";
    onSearch: (values: T) => void;
    children: (form: UseFormReturn<T>) => ReactNode;
};

export function Form<T extends FieldValues>({
    schema, initial, empty, mainButtonText, showAltButton=false, altButtonText="Cancel", direction, onSearch, children
}: Props<T>) {
    const form = useForm<T>({
        resolver: zodResolver(schema),
        defaultValues: initial as DefaultValues<T>,
    });

    return (
        <Flex
            component="form"
            onSubmit={form.handleSubmit(onSearch)}
            noValidate
            direction={direction ?? { base: "column", sm:"row" }}
            align={direction ? "flex-center" : { base: "stretch", sm: "flex-end" }}
            gap="sm"
        >
            {children(form)}
            <Group gap="sm" justify="space-between">
                <Button type="submit">{mainButtonText}</Button>
                {showAltButton && (
                    <Button type="button" onClick={() => form.reset(empty)}>{altButtonText}</Button>
                )}
            </Group>
        </Flex>    
    );
}