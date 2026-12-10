import { Link } from 'react-router-dom';
import { Calendar, Ticket, Users, Shield } from 'lucide-react';
import { Layout } from '../../components/layout/Layout';
import { Button } from '../../components/ui/Button';
import { Card, CardContent } from '../../components/ui/Card';

export function HomePage() {
  return (
    <Layout>
      <div className="space-y-12">
        {/* Hero Section */}
        <div className="text-center space-y-6">
          <h1 className="text-5xl font-bold text-gray-900">
            Welcome to TicketHub
          </h1>
          <p className="text-xl text-gray-600 max-w-2xl mx-auto">
            Your complete solution for event management, ticket sales, and seamless check-ins
          </p>
          <div className="flex justify-center space-x-4">
            <Link to="/events">
              <Button size="lg">Browse Events</Button>
            </Link>
            <Link to="/register">
              <Button variant="secondary" size="lg">Get Started</Button>
            </Link>
          </div>
        </div>

        {/* Features */}
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
          <Card>
            <CardContent className="p-6 text-center">
              <div className="flex justify-center mb-4">
                <div className="p-3 bg-blue-100 rounded-full">
                  <Calendar className="h-8 w-8 text-blue-600" />
                </div>
              </div>
              <h3 className="text-lg font-semibold mb-2">Event Management</h3>
              <p className="text-gray-600 text-sm">
                Create and manage events with ease
              </p>
            </CardContent>
          </Card>

          <Card>
            <CardContent className="p-6 text-center">
              <div className="flex justify-center mb-4">
                <div className="p-3 bg-green-100 rounded-full">
                  <Ticket className="h-8 w-8 text-green-600" />
                </div>
              </div>
              <h3 className="text-lg font-semibold mb-2">Online & POS Sales</h3>
              <p className="text-gray-600 text-sm">
                Sell tickets online and at venue
              </p>
            </CardContent>
          </Card>

          <Card>
            <CardContent className="p-6 text-center">
              <div className="flex justify-center mb-4">
                <div className="p-3 bg-purple-100 rounded-full">
                  <Users className="h-8 w-8 text-purple-600" />
                </div>
              </div>
              <h3 className="text-lg font-semibold mb-2">QR Check-ins</h3>
              <p className="text-gray-600 text-sm">
                Fast and secure entry with QR codes
              </p>
            </CardContent>
          </Card>

          <Card>
            <CardContent className="p-6 text-center">
              <div className="flex justify-center mb-4">
                <div className="p-3 bg-yellow-100 rounded-full">
                  <Shield className="h-8 w-8 text-yellow-600" />
                </div>
              </div>
              <h3 className="text-lg font-semibold mb-2">Secure Payouts</h3>
              <p className="text-gray-600 text-sm">
                Automated organizer payments
              </p>
            </CardContent>
          </Card>
        </div>

        {/* CTA Section */}
        <div className="bg-blue-50 rounded-2xl p-12 text-center">
          <h2 className="text-3xl font-bold text-gray-900 mb-4">
            Ready to get started?
          </h2>
          <p className="text-gray-600 mb-6 max-w-2xl mx-auto">
            Join thousands of event organizers and attendees using TicketHub for seamless event experiences
          </p>
          <Link to="/register">
            <Button size="lg">Create Your Account</Button>
          </Link>
        </div>
      </div>
    </Layout>
  );
}
