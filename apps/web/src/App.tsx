import {
    BrowserRouter,
    Navigate,
    Route,
    Routes,
} from "react-router";
import { PersonsPage } from "./features/persons/pages/PersonsPage";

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
                    element={<Navigate to="/persons" replace />}
                />
                <Route path="/persons" element={<PersonsPage />} />
                <Route path="*" element={<NotFoundPage />} />
            </Routes>
        </BrowserRouter>
    );
}

export default App;