
import React from 'react';
import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom';
import { AuthProvider, useAuth } from './context/AuthContext';
import LandingPage from './pages/LandingPage';
import { LoginPage, RegisterPage, VerifyOtpPage } from './pages/AuthPages';
import SelectModePage from './pages/SelectModePage';
import NomineeDetailsPage from './pages/NomineeDetailsPage';
import Dashboard from './pages/Dashboard';
import { Loader2 } from 'lucide-react';

const PrivateRoute = ({ children, requireMode = false }) => {
  const { user, loading } = useAuth();

  if (loading) return (
    <div className="flex items-center justify-center min-h-screen">
      <Loader2 className="animate-spin text-[var(--color-primary)]" size={32} />
    </div>
  );

  if (!user) return <Navigate to="/login" />;

  // If the route requires a mode to be selected (like Dashboard)
  // and the user hasn't selected one yet, redirect to selection page.
  if (requireMode && !user.mode) {
    return <Navigate to="/select-mode" />;
  }

  return children;
};

function App() {
  return (
    <Router>
      <AuthProvider>
        <Routes>
          <Route path="/" element={<LandingPage />} />
          <Route path="/login" element={<LoginPage />} />
          <Route path="/register" element={<RegisterPage />} />
          <Route path="/verify-otp" element={<VerifyOtpPage />} />

          <Route
            path="/select-mode"
            element={
              <PrivateRoute>
                <SelectModePage />
              </PrivateRoute>
            }
          />

          <Route
            path="/nominee-details"
            element={
              <PrivateRoute>
                <NomineeDetailsPage />
              </PrivateRoute>
            }
          />

          <Route
            path="/dashboard"
            element={
              <PrivateRoute requireMode={true}>
                <Dashboard />
              </PrivateRoute>
            }
          />
        </Routes>
      </AuthProvider>
    </Router>
  );
}

export default App;
