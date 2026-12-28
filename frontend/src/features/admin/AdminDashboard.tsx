import { Calendar, DollarSign, Ticket, Users } from 'lucide-react';
import { useDashboardStats } from './hooks';
import { Layout } from '../../components/layout/Layout';
import { PageHeading } from '../../components/layout/PageHeading';
import { MetricCard } from '../../components/shared/MetricCard';
import { ErrorMessage } from '../../components/shared/ErrorMessage';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { getApiErrorMessage } from '../../lib/axios';
import { formatCurrency } from '../../utils/format';

export function AdminDashboard() {
  const { data: stats, isLoading, error } = useDashboardStats();

  return (
    <Layout>
      <div className="dashboard-page space-y-6">
        <PageHeading
          title="Admin Overview"
          description="Platform performance and operational activity"
          eyebrow="Administration"
        />

        {isLoading ? (
          <LoadingSpinner />
        ) : error ? (
          <ErrorMessage message={getApiErrorMessage(error, 'Could not load platform statistics.')} />
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-4 gap-6">
            <MetricCard label="Total Events" value={stats?.totalEvents ?? 0} icon={<Calendar className="h-5 w-5" />} tone="blue" />
            <MetricCard label="Total Revenue" value={formatCurrency(stats?.totalRevenue ?? 0)} icon={<DollarSign className="h-5 w-5" />} tone="green" />
            <MetricCard label="Tickets Sold" value={stats?.totalTicketsSold ?? 0} icon={<Ticket className="h-5 w-5" />} tone="purple" />
            <MetricCard label="Total Bookings" value={stats?.totalBookings ?? 0} icon={<Users className="h-5 w-5" />} tone="yellow" />
          </div>
        )}
      </div>
    </Layout>
  );
}
