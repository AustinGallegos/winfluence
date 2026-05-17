import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom';
import './index.css';
import { AuthProvider } from './context/AuthContext';
import SportsHome from './SportsHome.jsx';
import CheckoutSuccess from './components/CheckoutSuccess.jsx';
import SportPage from './SportPage.jsx';
import ProfilePage from './ProfilePage.jsx';
import CreditsPage from './CreditsPage.jsx';
import LoginPage from './LoginPage.jsx';
import SignupPage from './SignupPage.jsx';
import ForgotPasswordPage from './ForgotPasswordPage.jsx';
import ResetPasswordPage from './ResetPasswordPage.jsx';

createRoot(document.getElementById('root')).render(
  <StrictMode>
    <AuthProvider>
      <BrowserRouter>
        <Routes>
          <Route path="/" element={<SportsHome />} />
          <Route path="/sport" element={<Navigate to="/" replace />} />
          <Route path="/sport/:sport" element={<SportPage />} />
          <Route path="/profile" element={<ProfilePage />} />
          <Route path="/credits" element={<CreditsPage />} />
          <Route path="/credits/success" element={<CheckoutSuccess />} />
          <Route path="/login" element={<LoginPage />} />
          <Route path="/forgot-password" element={<ForgotPasswordPage />} />
          <Route path="/reset-password" element={<ResetPasswordPage />} />
          <Route path="/signup" element={<SignupPage />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </BrowserRouter>
    </AuthProvider>
  </StrictMode>,
);
