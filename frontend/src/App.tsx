import React from "react";
import { BrowserRouter as Router, Routes, Route } from "react-router-dom";
import AppLayout from "@/components/AppLayout";
import PrepaidOverview from "@/pages/PrepaidOverview";
const App: React.FC = () => {
  return (
    <Router>
      <Routes>
        <Route
          path="/*"
          element={
            <AppLayout>
              <PrepaidOverview />
            </AppLayout>
          }
        />
      </Routes>
    </Router>
  );
};
export default App;