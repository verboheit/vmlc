import React from 'react';
import { Navigate, useSearchParams } from 'react-router';

export default function Register() {
  const [params] = useSearchParams();
  return <Navigate to={params.get('type') === 'volunteer' ? '/volunteers' : '/waitlist'} replace />;
}
