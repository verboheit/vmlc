import React from 'react';
import { BrowserRouter, Navigate, Route, Routes, useSearchParams } from 'react-router-dom';
import Header from './components/Header';
import Footer from './components/Footer';
import { FAQSection } from './components/FAQList';
import Home from './pages/Home';
import Volunteers from './pages/Volunteers';
import Waitlist from './pages/Waitlist';
import SupportUs from './pages/SupportUs';
import TermsAndConditions from './pages/TermsAndConditions';
import PrivacyPolicy from './pages/PrivacyPolicy';
import NotFound from './pages/NotFound';
import ScrollToTop from './components/ScrollToTop';

function RegistrationRedirect() {
  const [params] = useSearchParams();
  return <Navigate to={params.get('type') === 'volunteer' ? '/volunteers' : '/waitlist'} replace />;
}

export default function App() {
  return (
    <BrowserRouter>
      <ScrollToTop />
      <div className="min-h-screen bg-white font-sans text-slate-800">
        <a
          href="#main-content"
          className="sr-only focus:not-sr-only focus:fixed focus:left-4 focus:top-4 focus:z-[60] focus:rounded focus:bg-brand-blue focus:px-4 focus:py-3 focus:font-semibold focus:text-white focus:outline-2 focus:outline-offset-2 focus:outline-brand-blue"
        >
          Skip to content
        </a>
        <Header />
        <main id="main-content" tabIndex={-1} className="focus:outline-none">
          <Routes>
            <Route path="/" element={<Home />} />
            <Route path="/waitlist" element={<Waitlist />} />
            <Route path="/pre-register" element={<RegistrationRedirect />} />
            <Route path="/register" element={<RegistrationRedirect />} />
            <Route path="/volunteers" element={<Volunteers />} />
            <Route path="/faqs" element={<FAQSection />} />
            <Route path="/support-us" element={<SupportUs />} />
            <Route path="/terms-and-conditions" element={<TermsAndConditions />} />
            <Route path="/privacy-policy" element={<PrivacyPolicy />} />
            <Route path="*" element={<NotFound />} />
          </Routes>
        </main>
        <Footer />
      </div>
    </BrowserRouter>
  );
}
