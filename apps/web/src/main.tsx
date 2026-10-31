import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { AppProviders } from "./app/providers";
import App from "./App";
import "./index.css";
import "@mantine/core/styles.css"
import { MantineProvider } from "@mantine/core";
import { ModalsProvider } from "@mantine/modals"

createRoot(document.getElementById("root")!).render(
    <StrictMode>
        <AppProviders>
            <MantineProvider>
                <ModalsProvider>
                    <App />
                </ModalsProvider>
            </MantineProvider>
        </AppProviders>
    </StrictMode>,
);