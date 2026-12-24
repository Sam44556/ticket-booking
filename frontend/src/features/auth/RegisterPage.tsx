import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Link } from 'react-router-dom';
import { ArrowLeft, ArrowRight, Ticket } from 'lucide-react';
import { useRegister } from './hooks';
import { Button } from '../../components/ui/Button';
import { Input } from '../../components/ui/Input';
import { getApiErrorMessage } from '../../lib/axios';

const registerSchema = z.object({
  email: z.string().email('Invalid email address'),
  password: z.string().min(8, 'Password must be at least 8 characters'),
  fullName: z.string().min(2, 'Full name must be at least 2 characters'),
  phone: z.string().min(10, 'Please enter a valid phone number'),
});

type RegisterFormData = z.infer<typeof registerSchema>;

export function RegisterPage() {
  const { mutate: register, isPending, error } = useRegister();
  
  const {
    register: registerField,
    handleSubmit,
    formState: { errors },
  } = useForm<RegisterFormData>({
    resolver: zodResolver(registerSchema),
  });

  const onSubmit = (data: RegisterFormData) => {
    register(data);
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
          <p className="auth-intro">It only takes a minute to get started.</p>
          {error && <div className="notice notice-error">{getApiErrorMessage(error, 'Registration failed. Please try again.')}</div>}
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

              <Button
                type="submit"
                className="w-full"
                isLoading={isPending}
              >
                Create account <ArrowRight size={17} />
              </Button>
          </form>
          <p className="auth-switch">Already have an account? <Link to="/login">Sign in</Link></p>
        </div>
      </div>
    </div>
  );
}
