import type { ReactNode } from 'react';
import { Navbar } from './Navbar';

interface LayoutProps {
  children: ReactNode;
  mainClassName?: string;
}

export function Layout({ children, mainClassName = '' }: LayoutProps) {
  return (
    <div className="app-shell">
      <Navbar />
      <main className={`site-main ${mainClassName}`.trim()}>{children}</main>
    </div>
  );
}
