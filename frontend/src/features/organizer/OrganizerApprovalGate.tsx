import type { ReactNode } from 'react';
import axios from 'axios';
import { Layout } from '../../components/layout/Layout';
import { ErrorMessage } from '../../components/shared/ErrorMessage';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { getApiErrorMessage } from '../../lib/axios';
import { useAuthStore } from '../../store/authStore';
import { OrganizerApplicationPage } from './OrganizerApplicationPage';
import { useOrganizerProfile } from './hooks';

interface OrganizerApprovalGateProps {
  children: ReactNode;
}

export function OrganizerApprovalGate({ children }: OrganizerApprovalGateProps) {
  const user = useAuthStore((state) => state.user);
  const { data: organizer, isLoading, error } = useOrganizerProfile();

  if (isLoading) return <Layout><LoadingSpinner /></Layout>;
  if (error && !isProfileNotFound(error)) {
    return <Layout><ErrorMessage message={getApiErrorMessage(error, 'Could not verify your organizer application.')} /></Layout>;
  }
  if (organizer?.verificationStatus !== 'approved' || user?.isActive === false) {
    return <OrganizerApplicationPage />;
  }

  return <>{children}</>;
}

function isProfileNotFound(error: unknown): boolean {
  return axios.isAxiosError(error) && error.response?.status === 404;
}
