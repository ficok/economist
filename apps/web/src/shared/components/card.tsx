import { Flex, Paper, Title, type FlexProps } from "@mantine/core";
import type { ReactNode } from "react";

type CardProps = Omit<FlexProps, "direction"> & {
    title?: string;
    direction?: 'row' | 'column';
    border?: boolean;
    children: ReactNode;
};

export function Card({
    title,
    direction = "column",
    border = false,
    children,
    ...flexProps
}: CardProps) {
    return (
        <Paper withBorder={border} p="md" radius="md">
            {title && (
                <Title order={5} mb="md">
                    {title}
                </Title>
            )}
            <Flex direction={direction} gap="sm" {...flexProps}>
                {children}
            </Flex>
        </Paper>
    );
}