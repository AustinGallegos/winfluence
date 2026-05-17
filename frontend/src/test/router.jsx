import { useEffect } from 'react';
import { useLocation } from 'react-router-dom';

export function LocationTracker({ onChange }) {
  const location = useLocation();

  useEffect(() => {
    onChange?.(location);
  }, [location, onChange]);

  return null;
}
