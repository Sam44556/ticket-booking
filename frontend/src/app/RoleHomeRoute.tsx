import { Navigate } from 'react-router-dom';
import { Layout } from '../components/layout/Layout';
import { HomePage } from '../features/home/HomePage';
import { useAuthStore } from '../store/authStore';
import { roleDashboardPaths } from './roleNavigation';

export function RoleHomeRoute() {
  const user = useAuthStore((state) => state.user);

  if (user && user.role !== 'customer') {
    return <Navigate to={roleDashboardPaths[user.role]} replace />;
  }

  return <Layout mainClassName="home-main"><HomePage /></Layout>;
}
