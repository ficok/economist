import {
    BrowserRouter,
    Navigate,
    Route,
    Routes,
} from "react-router";
import { PersonsPage } from "@/features/person/pages/PersonsPage";
import { UsersPage } from "@/features/user/pages/UsersPage";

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
            <Routes>
                <Route
                    path="/"
                    element={<Navigate to="/person" replace />}
                />
                <Route path="/person" element={<PersonsPage />} />
                <Route path="/user" element={<UsersPage />} />
                <Route path="*" element={<NotFoundPage />} />
            </Routes>
        </BrowserRouter>
    );
}

export default App;