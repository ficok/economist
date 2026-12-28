import { AppShell, Burger, Button, Group, NavLink, Text } from "@mantine/core";
import { useDisclosure } from "@mantine/hooks";
import { Link, Outlet, useLocation } from "react-router";
import { useLogout } from "@/features/auth/hooks";
import { useAuthStore } from "@/shared/http/authStore";

const links = [
    { label: "People", to: "/person" },
    { label: "Transactions", to: "/transaction" },
    { label: "Users", to: "/user" },
];

export function AppLayout() {
    const [opened, { toggle, close }] = useDisclosure();
    const { pathname } = useLocation();
    const sessionId = useAuthStore((s) => s.session?.sessionId);
    const logout = useLogout();
    
    return (
        <AppShell
            header={{ height: 56 }}
            navbar={{width: 240, breakpoint: "sm", collapsed: { mobile: !opened }}}
            padding="md">
            <AppShell.Header>
                <Group h="100%" px="md" justify="space-between">
                    <Burger opened={opened} onClick={toggle} hiddenFrom="sm" size="sm" aria-label="Toggle navigation" />
                    <Group ml="auto">
                        {logout.isError && <Text c="red" size="sm" role="alert">Could not sign out. Try again.</Text>}
                        <Button variant="subtle" loading={logout.isPending} onClick={() => {
                            if (sessionId) logout.mutate(sessionId);
                        }}>Sign out</Button>
                    </Group>
                </Group>
            </AppShell.Header>
            
            <AppShell.Navbar p="xs">
                {links.map((l) => (
                    <NavLink
                        key={l.to}
                        component={Link}
                        to={l.to}
                        label={l.label}
                        active={pathname.startsWith(l.to)}
                        onClick={close}
                    />
                ))}
            </AppShell.Navbar>
            
            <AppShell.Main>
                <Outlet />
            </AppShell.Main>
        </AppShell>
    );
}
