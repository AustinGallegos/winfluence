import '@testing-library/jest-dom/vitest';
import { cleanup } from '@testing-library/react';
import { afterEach } from 'vitest';

if (!import.meta.env.VITE_API_BASE_URL) {
  import.meta.env.VITE_API_BASE_URL = 'http://localhost:3000';
}

if (!import.meta.env.VITE_STRIPE_PUBLISHABLE_KEY) {
  import.meta.env.VITE_STRIPE_PUBLISHABLE_KEY = 'pk_test_123';
}

afterEach(() => {
  cleanup();
});
