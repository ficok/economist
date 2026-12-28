import {
    BrowserRouter,
    Navigate,
    Route,
    Routes,
} from "react-router";
import { PersonsPage } from "@/features/person/pages/PersonsPage";
import { TransactionsPage } from "@/features/transaction/pages/TransactionsPage";
import { UsersPage } from "@/features/user/pages/UsersPage";
import { AppLayout } from "./shared/components/AppLayout";
import { SessionBootstrap } from "@/features/auth/components/SessionBootstrap";
import { LoginPage } from "@/features/auth/pages/LoginPage";
import { RequireAuth } from "@/shared/http/RequireAuth";

function NotFoundPage() {
    return (
        <main>
            <h1>Page not found</h1>
            <p>The requested page does not exist.</p>
        </main>
    );
}

function App() {
    return (
        <BrowserRouter>
            <SessionBootstrap>
                <Routes>
                    <Route path="/login" element={<LoginPage />} />
                    <Route element={<RequireAuth />}>
                        <Route path="/" element={<Navigate to="/person" replace />} />
                        <Route element={<AppLayout />}>
                            <Route path="/person" element={<PersonsPage />} />
                            <Route path="/transaction" element={<TransactionsPage />} />
                            <Route path="/user" element={<UsersPage />} />
                            <Route path="*" element={<NotFoundPage />} />
                        </Route>
                    </Route>
                </Routes>
            </SessionBootstrap>
        </BrowserRouter>
    );
}

export default App;
