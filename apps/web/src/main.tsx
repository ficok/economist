import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { AppProviders } from "./app/providers";
import App from "./App";
import "./index.css";
import "@mantine/core/styles.css"
import { MantineProvider } from "@mantine/core";
import { ModalsProvider } from "@mantine/modals"
import { theme } from "@/shared/theme"

createRoot(document.getElementById("root")!).render(
    <StrictMode>
        <AppProviders>
            <MantineProvider theme={theme} defaultColorScheme="auto">
                <ModalsProvider>
                    <App />
                </ModalsProvider>
            </MantineProvider>
        </AppProviders>
    </StrictMode>,
);