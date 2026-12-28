import { Link } from 'react-router-dom';
import { Calendar, DollarSign } from 'lucide-react';
import { useOrganizerEvents } from '../events/hooks';
import { useBalance } from './hooks';
import { Layout } from '../../components/layout/Layout';
import { PageHeading } from '../../components/layout/PageHeading';
import { MetricCard } from '../../components/shared/MetricCard';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { Button } from '../../components/ui/Button';
import { getApiErrorMessage } from '../../lib/axios';
import { formatCurrency } from '../../utils/format';

export function OrganizerDashboard() {
  const {
    data: eventsData,
    isLoading: eventsLoading,
    error: eventsError,
    refetch: refetchEvents,
  } = useOrganizerEvents();
  const {
    data: balance,
    isLoading: balanceLoading,
    error: balanceError,
    refetch: refetchBalance,
  } = useBalance();

  return (
    <Layout>
      <div className="dashboard-page space-y-6">
        <PageHeading
          title="Organizer overview"
          description="Track your event portfolio and earnings"
          eyebrow="Organizer"
          action={
            <div className="flex flex-wrap gap-2">
              <Link to="/organizer/staff"><Button variant="secondary">POS & Scanners</Button></Link>
              <Link to="/organizer/events"><Button>Manage events</Button></Link>
            </div>
          }
        />

        {eventsLoading || balanceLoading ? (
          <LoadingSpinner />
        ) : (
          <div className="space-y-4">
            {eventsError && (
              <div className="notice notice-error flex items-center justify-between gap-4" role="alert">
                <span>Events: {getApiErrorMessage(eventsError, 'Could not load your events.')}</span>
                <Button size="sm" variant="secondary" onClick={() => void refetchEvents()}>Retry</Button>
              </div>
            )}
            {balanceError && (
              <div className="notice notice-error flex items-center justify-between gap-4" role="alert">
                <span>Balance: {getApiErrorMessage(balanceError, 'Could not load your balance.')}</span>
                <Button size="sm" variant="secondary" onClick={() => void refetchBalance()}>Retry</Button>
              </div>
            )}
            <div className="grid grid-cols-1 md:grid-cols-4 gap-6">
              <MetricCard label="Total Events" value={eventsData?.data.length ?? 0} icon={<Calendar className="h-5 w-5" />} tone="blue" />
              <MetricCard label="Available Balance" value={balance ? formatCurrency(balance.availableAmount) : formatCurrency(0)} icon={<DollarSign className="h-5 w-5" />} tone="green" />
              <MetricCard label="Pending Balance" value={balance ? formatCurrency(balance.pendingPayoutAmount) : formatCurrency(0)} icon={<DollarSign className="h-5 w-5" />} tone="yellow" />
              <MetricCard label="Total Earned" value={balance ? formatCurrency(balance.totalEarnedAmount) : formatCurrency(0)} icon={<DollarSign className="h-5 w-5" />} tone="purple" />
            </div>
          </div>
        )}
      </div>
    </Layout>
  );
}
