import { useState, type FormEvent } from 'react';
import { useBalance } from './hooks';
import { useMyPayouts, useRequestPayout } from '../payouts/hooks';
import { Layout } from '../../components/layout/Layout';
import { PageHeading } from '../../components/layout/PageHeading';
import { MetricCard } from '../../components/shared/MetricCard';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { ErrorMessage } from '../../components/shared/ErrorMessage';
import { LoadingSpinner } from '../../components/shared/LoadingSpinner';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../../components/ui/Table';
import { getApiErrorMessage } from '../../lib/axios';
import type { PayoutMethod } from '../../types/api';
import { formatCurrency, formatDateTime } from '../../utils/format';

export function OrganizerBalancePage() {
  const { data: balance, isLoading: balanceLoading, error: balanceError } = useBalance();
  const { data: payouts, isLoading: payoutsLoading, error: payoutsError } = useMyPayouts();
  const { mutate: requestPayout, isPending, isSuccess, error: requestError } = useRequestPayout();
  const [amount, setAmount] = useState('');
  const [method, setMethod] = useState<PayoutMethod>('bank_transfer');
  const [account, setAccount] = useState('');
  const [formError, setFormError] = useState('');

  const submitPayoutRequest = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const amountInCents = Math.round(Number(amount) * 100);
    if (!balance || !Number.isFinite(amountInCents) || amountInCents < 1 || amountInCents > balance.availableAmount) {
      setFormError('Enter an amount greater than zero and no higher than your available balance.');
      return;
    }
    if (!account.trim()) {
      setFormError('Enter your payout account number or mobile wallet.');
      return;
    }
    setFormError('');
    requestPayout(
      {
        amountInCents,
        currency: 'ETB',
        method,
        destinationDetails: { account: account.trim() },
      },
      {
        onSuccess: () => {
          setAmount('');
          setAccount('');
        },
      }
    );
  };

  return (
    <Layout>
      <div className="dashboard-page space-y-6">
        <PageHeading title="Balance & payouts" description="Review your earnings and request a payout" eyebrow="Organizer finances" />
        {balanceLoading || payoutsLoading ? (
          <LoadingSpinner />
        ) : balanceError ? (
          <ErrorMessage message={getApiErrorMessage(balanceError, 'Could not load your balance.')} />
        ) : payoutsError ? (
          <ErrorMessage message={getApiErrorMessage(payoutsError, 'Could not load your payout history.')} />
        ) : (
          <>
            <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
              <MetricCard label="Available" value={formatCurrency(balance?.availableAmount ?? 0)} icon={<span>ETB</span>} tone="green" />
              <MetricCard label="Pending" value={formatCurrency(balance?.pendingPayoutAmount ?? 0)} icon={<span>ETB</span>} tone="yellow" />
              <MetricCard label="Total earned" value={formatCurrency(balance?.totalEarnedAmount ?? 0)} icon={<span>ETB</span>} tone="purple" />
            </div>
            <Card>
              <CardHeader><CardTitle>Request a payout</CardTitle></CardHeader>
              <CardContent>
                <form className="grid grid-cols-1 md:grid-cols-4 gap-4 items-end" onSubmit={submitPayoutRequest}>
                  <div>
                    <label htmlFor="payout-amount" className="block text-sm font-medium text-gray-700 mb-1">Amount (ETB)</label>
                    <input
                      id="payout-amount"
                      className="form-control"
                      type="number"
                      min="0.01"
                      step="0.01"
                      max={(balance?.availableAmount ?? 0) / 100}
                      value={amount}
                      onChange={(event) => setAmount(event.target.value)}
                      required
                    />
                  </div>
                  <div>
                    <label htmlFor="payout-method" className="block text-sm font-medium text-gray-700 mb-1">Payout Method</label>
                    <select
                      id="payout-method"
                      className="form-control"
                      value={method}
                      onChange={(event) => setMethod(event.target.value as PayoutMethod)}
                    >
                      <option value="bank_transfer">Bank Transfer</option>
                      <option value="mobile_money">Mobile Money</option>
                      <option value="other">Other</option>
                    </select>
                  </div>
                  <div>
                    <label htmlFor="payout-account" className="block text-sm font-medium text-gray-700 mb-1">Account / Phone</label>
                    <input
                      id="payout-account"
                      className="form-control"
                      type="text"
                      placeholder="1000123456789"
                      value={account}
                      onChange={(event) => setAccount(event.target.value)}
                      required
                    />
                  </div>
                  <Button type="submit" isLoading={isPending} disabled={!balance?.availableAmount}>Request payout</Button>
                </form>
                {isSuccess && <p className="notice notice-success mt-4" role="status">Payout request submitted.</p>}
                {(formError || requestError) && (
                  <ErrorMessage message={formError || getApiErrorMessage(requestError, 'Could not request this payout.')} />
                )}
              </CardContent>
            </Card>
            <Card>
              <CardHeader><CardTitle>Payout history</CardTitle></CardHeader>
              <CardContent>
                {payouts?.length ? (
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead>Requested</TableHead>
                        <TableHead>Method</TableHead>
                        <TableHead>Amount</TableHead>
                        <TableHead>Status</TableHead>
                        <TableHead>Details</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {payouts.map((payout) => (
                        <TableRow key={payout.id}>
                          <TableCell>{payout.requestedAt ? formatDateTime(payout.requestedAt) : '-'}</TableCell>
                          <TableCell className="capitalize">{payout.method ? payout.method.replace('_', ' ') : '-'}</TableCell>
                          <TableCell className="font-semibold">{formatCurrency(payout.amountInCents)}</TableCell>
                          <TableCell><span className={`status-pill status-pill-${payout.status}`}>{payout.status}</span></TableCell>
                          <TableCell>{payout.rejectionReason || (payout.processedAt ? formatDateTime(payout.processedAt) : '-')}</TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                ) : (
                  <div className="empty-state"><h2>No payout requests</h2><p>Your payout requests will appear here.</p></div>
                )}
              </CardContent>
            </Card>
          </>
        )}
      </div>
    </Layout>
  );
}
