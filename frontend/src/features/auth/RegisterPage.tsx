import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Link, useSearchParams } from 'react-router-dom';
import { ArrowLeft, ArrowRight, Building2, Ticket, UserCheck } from 'lucide-react';
import { useRegister, useRegisterOrganizerAccount } from './hooks';
import { Button } from '../../components/ui/Button';
import { Input } from '../../components/ui/Input';
import { getApiErrorMessage } from '../../lib/axios';
import { VerificationPhotoField } from '../organizer/VerificationPhotoField';

const baseFields = {
  email: z.string().email('Invalid email address'),
  password: z.string().min(8, 'Password must be at least 8 characters'),
  fullName: z.string().min(2, 'Full name must be at least 2 characters'),
  phone: z.string().min(10, 'Please enter a valid phone number'),
};

const attendeeSchema = z.object({
  ...baseFields,
  organizationName: z.string().optional(),
  address: z.string().optional(),
  description: z.string().optional(),
  verificationDocument: z.string().optional(),
});

const organizerSchema = z.object({
  ...baseFields,
  organizationName: z.string().min(2, 'Organization name must be at least 2 characters').max(150),
  address: z.string().max(500).optional(),
  description: z.string().max(1000).optional(),
  verificationDocument: z.string().min(1, 'Please upload a verification photo of your organization'),
});

type RegisterFormData = z.infer<typeof attendeeSchema>;
type AccountType = 'attendee' | 'organizer';

export function RegisterPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const accountType: AccountType =
    searchParams.get('role') === 'organizer' ? 'organizer' : 'attendee';

  const setAccountType = (role: AccountType) => {
    setSearchParams(role === 'organizer' ? { role: 'organizer' } : {}, { replace: true });
  };

  const {
    mutate: registerAttendee,
    isPending: isAttendeePending,
    error: attendeeError,
  } = useRegister();
  const {
    mutate: registerOrganizerAccount,
    isPending: isOrganizerPending,
    error: organizerError,
  } = useRegisterOrganizerAccount();

  const isPending = isAttendeePending || isOrganizerPending;
  const activeError = accountType === 'organizer' ? organizerError : attendeeError;

  const [verificationPhoto, setVerificationPhoto] = useState('');

  const {
    register: registerField,
    handleSubmit,
    setValue,
    formState: { errors },
  } = useForm<RegisterFormData>({
    resolver: zodResolver(accountType === 'organizer' ? organizerSchema : attendeeSchema),
    defaultValues: {
      verificationDocument: '',
    },
  });

  const onSubmit = (data: RegisterFormData) => {
    if (accountType === 'organizer') {
      registerOrganizerAccount({
        fullName: data.fullName,
        email: data.email,
        phone: data.phone,
        password: data.password,
        organizationName: (data.organizationName ?? '').trim(),
        address: (data.address ?? '').trim(),
        description: (data.description ?? '').trim(),
        verificationDocument: data.verificationDocument ?? '',
      });
      return;
    }

    registerAttendee({
      fullName: data.fullName,
      email: data.email,
      phone: data.phone,
      password: data.password,
    });
  };

  return (
    <div className="auth-shell auth-shell-register">
      <Link to="/" className="auth-back"><ArrowLeft size={16} /> Back to Evently</Link>
      <div className="auth-promo auth-promo-register">
        <Link to="/" className="brand auth-brand"><span className="brand-mark"><Ticket size={19} /></span><span>event<span className="brand-accent">ly</span></span></Link>
        <div className="auth-promo-copy"><span className="eyebrow eyebrow-light">The city is your stage</span><h1>Your next<br />great memory<br />is out there.</h1><p>Create your account, save your spot, and make every evening count.</p></div>
        <span className="auth-promo-foot">One account. A world of experiences.</span>
      </div>
      <div className="auth-form-area">
        <div className="auth-form-card">
          <span className="eyebrow">Join the crowd</span>
          <h2>Create your account</h2>
          <p className="auth-intro">
            {accountType === 'organizer'
              ? 'Register your organization and upload a verification photo for administrator review.'
              : 'It only takes a minute to get started.'}
          </p>
          <div className="auth-role-tabs" role="tablist" aria-label="Account type">
            <button
              type="button"
              role="tab"
              aria-selected={accountType === 'attendee'}
              className={`auth-role-tab${accountType === 'attendee' ? ' auth-role-tab-active' : ''}`}
              onClick={() => setAccountType('attendee')}
            >
              <UserCheck size={15} aria-hidden="true" />
              Attendee
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={accountType === 'organizer'}
              className={`auth-role-tab${accountType === 'organizer' ? ' auth-role-tab-active' : ''}`}
              onClick={() => setAccountType('organizer')}
            >
              <Building2 size={15} aria-hidden="true" />
              Organizer
            </button>
          </div>
          {activeError && <div className="notice notice-error">{getApiErrorMessage(activeError, 'Registration failed. Please try again.')}</div>}
          <form onSubmit={handleSubmit(onSubmit)} className="auth-form">
            <Input
              label="Full Name"
              placeholder="John Doe"
              error={errors.fullName?.message}
              {...registerField('fullName')}
            />

            <Input
              label="Email"
              type="email"
              placeholder="you@example.com"
              error={errors.email?.message}
              {...registerField('email')}
            />

            <Input
              label="Phone"
              type="tel"
              placeholder="+251912345678"
              error={errors.phone?.message}
              {...registerField('phone')}
            />

            <Input
              label="Password"
              type="password"
              placeholder="••••••••"
              error={errors.password?.message}
              {...registerField('password')}
            />

            {accountType === 'organizer' && (
              <>
                <Input
                  label="Organization Name"
                  placeholder="Addis Live Events"
                  error={errors.organizationName?.message}
                  {...registerField('organizationName')}
                />

                <Input
                  label="Address"
                  placeholder="Bole, Addis Ababa"
                  error={errors.address?.message}
                  {...registerField('address')}
                />

                <div>
                  <label htmlFor="register-org-description" className="block text-sm font-medium text-gray-700 mb-1">
                    Description
                  </label>
                  <textarea
                    id="register-org-description"
                    className="form-control"
                    rows={3}
                    placeholder="Tell us about the events you plan to host..."
                    {...registerField('description')}
                  />
                  {errors.description?.message && (
                    <p className="mt-1 text-sm text-red-600">{errors.description.message}</p>
                  )}
                </div>

                <VerificationPhotoField
                  id="register-verification-photo"
                  value={verificationPhoto}
                  error={errors.verificationDocument?.message}
                  onChange={(dataUrl) => {
                    setVerificationPhoto(dataUrl);
                    setValue('verificationDocument', dataUrl, { shouldValidate: true });
                  }}
                />
              </>
            )}

            <Button
              type="submit"
              className="w-full"
              isLoading={isPending}
            >
              {accountType === 'organizer' ? 'Submit organizer request' : 'Create account'}{' '}
              <ArrowRight size={17} />
            </Button>
          </form>
          <p className="auth-switch">Already have an account? <Link to="/login">Sign in</Link></p>
        </div>
      </div>
    </div>
  );
}
