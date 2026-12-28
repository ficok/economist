import { AppShell, Burger, NavLink } from "@mantine/core";
import { useDisclosure } from "@mantine/hooks";
import { Link, Outlet, useLocation } from "react-router";

const links = [
    { label: "People", to: "/person" },
    { label: "Transactions", to: "/transaction" },
    { label: "Users", to: "/user" },
];

export function AppLayout() {
    const [opened, { toggle, close }] = useDisclosure();
    const { pathname } = useLocation();
    
    return (
        <AppShell
            header={{ height: 56 }}
            navbar={{width: 240, breakpoint: "sm", collapsed: { mobile: !opened }}}
            padding="md">
            <AppShell.Header>
                <Burger opened={opened} onClick={toggle} hiddenFrom="sm" size="sm" m="md"/>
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
