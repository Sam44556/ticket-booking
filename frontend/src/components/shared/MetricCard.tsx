import type { ReactNode } from 'react';
import { Card, CardContent } from '../ui/Card';

interface MetricCardProps {
  label: string;
  value: string | number;
  icon: ReactNode;
  tone: 'blue' | 'green' | 'purple' | 'yellow' | 'red';
}

export function MetricCard({ label, value, icon, tone }: MetricCardProps) {
  return (
    <Card className="metric-card">
      <CardContent className="p-6">
        <div className="metric-card-content">
          <div>
            <p className="metric-card-label">{label}</p>
            <p className="metric-card-value">{value}</p>
          </div>
          <span className={`metric-card-icon metric-card-icon-${tone}`}>{icon}</span>
        </div>
      </CardContent>
    </Card>
  );
}
