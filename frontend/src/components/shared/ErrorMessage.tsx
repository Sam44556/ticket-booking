import { AlertCircle } from 'lucide-react';

interface ErrorMessageProps {
  message: string;
}

export function ErrorMessage({ message }: ErrorMessageProps) {
  return (
    <div className="state-message flex items-center justify-center min-h-[400px]">
      <div className="state-message-content">
        <span className="state-message-icon"><AlertCircle className="h-5 w-5" /></span>
        <span>{message}</span>
      </div>
    </div>
  );
}
