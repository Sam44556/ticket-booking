import { useCallback, useEffect, useState } from 'react';
import axios from 'axios';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Clock3 } from 'lucide-react';
import { useNavigate } from 'react-router-dom';
import { authApi } from '../auth/api';
import { Layout } from '../../components/layout/Layout';
import { PageHeading } from '../../components/layout/PageHeading';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { Input } from '../../components/ui/Input';
import { ErrorMessage } from '../../components/shared/ErrorMessage';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { getApiErrorMessage } from '../../lib/axios';
import { useAuthStore } from '../../store/authStore';
import type { OrganizerRegisterRequest } from '../../types/auth';
import { VerificationPhotoField } from './VerificationPhotoField';
import { useOrganizerProfile, useRegisterOrganizer } from './hooks';

const applicationSchema = z.object({
  organizationName: z.string().min(2).max(150),
  contactEmail: z.string().email(),
  contactPhone: z.string().min(7).max(20),
  description: z.string().max(1000),
  address: z.string().max(500),
  verificationDocument: z.string().min(1, 'Please upload a verification photo of your organization'),
});

function isProfileNotFound(error: unknown): boolean {
  return axios.isAxiosError(error) && error.response?.status === 404;
}

export function OrganizerApplicationPage() {
  const { data: organizer, isLoading, error, refetch } = useOrganizerProfile();
  const { mutate: submitApplication, isPending, error: applicationError } = useRegisterOrganizer();
  const user = useAuthStore((state) => state.user);
  const setAuth = useAuthStore((state) => state.setAuth);
  const navigate = useNavigate();
  const [refreshError, setRefreshError] = useState('');
  const [isRefreshing, setIsRefreshing] = useState(false);
  const [verificationPhoto, setVerificationPhoto] = useState('');

  const {
    register,
    handleSubmit,
    setValue,
    formState: { errors },
  } = useForm<OrganizerRegisterRequest>({
    resolver: zodResolver(applicationSchema),
    defaultValues: {
      organizationName: '',
      contactEmail: user?.email ?? '',
      contactPhone: user?.phone ?? '',
      description: '',
      address: '',
      verificationDocument: '',
    },
  });

  const activateOrganizerAccess = useCallback(async () => {
    setIsRefreshing(true);
    setRefreshError('');
    try {
      const session = await authApi.refreshSession();
      if (session.user.role !== 'organizer' || session.user.isActive === false) {
        throw new Error('Approval is complete, but organizer access is not active yet. Please check again shortly.');
      }
      setAuth(session.user, session.token);
      navigate('/organizer/dashboard', { replace: true });
    } catch (refreshFailure) {
      setRefreshError(getApiErrorMessage(refreshFailure, 'Could not activate organizer access. Please try again.'));
    } finally {
      setIsRefreshing(false);
    }
  }, [navigate, setAuth]);

  useEffect(() => {
    if (organizer?.verificationStatus !== 'approved') {
      return;
    }

    if (user?.role === 'organizer' && user?.isActive !== false) {
      navigate('/organizer/dashboard', { replace: true });
      return;
    }

    let active = true;
    void authApi.refreshSession().then((session) => {
      if (!active) return;
      if (session.user.role !== 'organizer' || session.user.isActive === false) {
        setRefreshError('Approval is complete, but organizer access is not active yet. Please check again shortly.');
        return;
      }
      setAuth(session.user, session.token);
      navigate('/organizer/dashboard', { replace: true });
    }).catch((refreshFailure: unknown) => {
      if (active) {
        setRefreshError(getApiErrorMessage(refreshFailure, 'Could not activate organizer access. Please try again.'));
      }
    });

    return () => {
      active = false;
    };
  }, [navigate, organizer?.verificationStatus, setAuth, user?.isActive, user?.role]);

  if (isLoading || isRefreshing || (organizer?.verificationStatus === 'approved' && !refreshError)) {
    return <Layout><LoadingSpinner /></Layout>;
  }

  if (error && !isProfileNotFound(error)) {
    return <Layout><ErrorMessage message={getApiErrorMessage(error, 'Could not load your organizer application.')} /></Layout>;
  }

  if (organizer?.verificationStatus === 'approved') {
    return (
      <Layout>
        <div className="dashboard-page space-y-6">
          <PageHeading title="Organizer application" description="Your application has been approved." eyebrow="Organizer access" />
          {refreshError && <ErrorMessage message={refreshError} />}
          <Button onClick={() => void activateOrganizerAccess()} isLoading={isRefreshing}>Activate organizer access</Button>
        </div>
      </Layout>
    );
  }

  if (organizer?.verificationStatus === 'pending') {
    return (
      <Layout>
        <div className="dashboard-page space-y-6">
          <PageHeading title="Organizer application" description="Your application status and next steps" eyebrow="Organizer access" />
          <Card>
            <CardContent className="p-6">
              <div className="empty-state">
                <Clock3 size={32} aria-hidden="true" />
                <h2>Application under review</h2>
                <p>Your request is being processed. You can access organizer tools after an administrator approves your application.</p>
                <Button onClick={() => void refetch()}>Check status</Button>
              </div>
            </CardContent>
          </Card>
        </div>
      </Layout>
    );
  }

  if (organizer?.verificationStatus === 'rejected') {
    return (
      <Layout>
        <div className="dashboard-page space-y-6">
          <PageHeading title="Organizer application" description="Your application status and next steps" eyebrow="Organizer access" />
          <Card>
            <CardContent>
              <div className="empty-state">
                <h2>Application not approved</h2>
                <p>Your organizer application was not approved. Contact an administrator if you need more information.</p>
              </div>
            </CardContent>
          </Card>
        </div>
      </Layout>
    );
  }

  return (
    <Layout>
      <div className="dashboard-page space-y-6">
        <PageHeading
          title="Apply to become an organizer"
          description="Submit your organization details for administrator review."
          eyebrow="Organizer access"
        />
        <Card>
          <CardHeader><CardTitle>Organization details</CardTitle></CardHeader>
          <CardContent>
            {applicationError && <ErrorMessage message={getApiErrorMessage(applicationError, 'Could not submit your application.')} />}
            {refreshError && (
              <div className="space-y-3">
                <ErrorMessage message={refreshError} />
                <Button onClick={() => void activateOrganizerAccess()} isLoading={isRefreshing}>Try again</Button>
              </div>
            )}
            <form className="space-y-4" onSubmit={handleSubmit((data) => submitApplication(data))}>
              <Input
                label="Organization name"
                error={errors.organizationName?.message}
                {...register('organizationName')}
              />
              <Input
                label="Contact email"
                type="email"
                error={errors.contactEmail?.message}
                {...register('contactEmail')}
              />
              <Input
                label="Contact phone"
                type="tel"
                error={errors.contactPhone?.message}
                {...register('contactPhone')}
              />
              <Input
                label="Address"
                error={errors.address?.message}
                {...register('address')}
              />
              <div>
                <label htmlFor="organizer-description" className="block text-sm font-medium text-gray-700 mb-1">Description</label>
                <textarea
                  id="organizer-description"
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg shadow-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
                  rows={4}
                  {...register('description')}
                />
                {errors.description?.message && <p className="mt-1 text-sm text-red-600">{errors.description.message}</p>}
              </div>
              <VerificationPhotoField
                id="organizer-verification-photo"
                value={verificationPhoto}
                error={errors.verificationDocument?.message}
                onChange={(dataUrl) => {
                  setVerificationPhoto(dataUrl);
                  setValue('verificationDocument', dataUrl, { shouldValidate: true });
                }}
              />
              <Button type="submit" isLoading={isPending}>Submit application</Button>
            </form>
          </CardContent>
        </Card>
      </div>
    </Layout>
  );
}
