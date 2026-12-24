import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Link, useLocation } from 'react-router-dom';
import { ArrowLeft, ArrowRight, Ticket } from 'lucide-react';
import { useLogin } from './hooks';
import { Button } from '../../components/ui/Button';
import { Input } from '../../components/ui/Input';
import { getApiErrorMessage } from '../../lib/axios';

const loginSchema = z.object({
  email: z.string().email('Invalid email address'),
  password: z.string().min(6, 'Password must be at least 6 characters'),
});

type LoginFormData = z.infer<typeof loginSchema>;

export function LoginPage() {
  const { mutate: login, isPending, error } = useLogin();
  const registered = (useLocation().state as { registered?: boolean } | null)?.registered;
  
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<LoginFormData>({
    resolver: zodResolver(loginSchema),
  });

  const onSubmit = (data: LoginFormData) => {
    login(data);
  };

  return (
    <div className="auth-shell">
      <Link to="/" className="auth-back"><ArrowLeft size={16} /> Back to Evently</Link>
      <div className="auth-promo auth-promo-login">
        <Link to="/" className="brand auth-brand"><span className="brand-mark"><Ticket size={19} /></span><span>event<span className="brand-accent">ly</span></span></Link>
        <div className="auth-promo-copy"><span className="eyebrow eyebrow-light">Make room for a little magic</span><h1>Good nights<br />start with a plan.</h1><p>Find your people, find your event, and get ready for a story worth telling.</p></div>
        <span className="auth-promo-foot">Find your next favorite thing.</span>
      </div>
      <div className="auth-form-area">
        <div className="auth-form-card">
          <span className="eyebrow">Welcome back</span>
          <h2>Sign in to Evently</h2>
          <p className="auth-intro">Pick up where the good times left off.</p>
          {registered && <div className="notice notice-success">Account created. Sign in with your new details to continue.</div>}
          {error && <div className="notice notice-error">{getApiErrorMessage(error, 'Login failed. Please try again.')}</div>}
          <form onSubmit={handleSubmit(onSubmit)} className="auth-form">
              <Input
                label="Email"
                type="email"
                placeholder="you@example.com"
                error={errors.email?.message}
                {...register('email')}
              />

              <Input
                label="Password"
                type="password"
                placeholder="••••••••"
                error={errors.password?.message}
                {...register('password')}
              />

              <Button
                type="submit"
                className="w-full"
                isLoading={isPending}
              >
                Sign in <ArrowRight size={17} />
              </Button>
          </form>
          <p className="auth-switch">New to Evently? <Link to="/register">Create an account</Link></p>
        </div>
      </div>
    </div>
  );
}
