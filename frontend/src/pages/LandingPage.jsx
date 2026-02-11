
import React from 'react';
import { Link } from 'react-router-dom';
import { CheckCircle, Zap, Shield } from 'lucide-react';

const LandingPage = () => {
    return (
        <div className="min-h-screen bg-[var(--color-bg)] text-[var(--color-text)]">
            {/* Navbar */}
            <nav className="container flex items-center justify-between py-6">
                <div className="text-2xl font-bold tracking-tight text-[var(--color-primary)]">
                    FOCUS TRACKER
                </div>
                <div className="flex gap-4">
                    <Link to="/login" className="btn btn-outline">Login</Link>
                    <Link to="/register" className="btn btn-primary">Get Started</Link>
                </div>
            </nav>

            {/* Hero */}
            <main className="container flex flex-col items-center justify-center text-center mt-20">
                <h1 className="text-5xl md:text-7xl font-extrabold tracking-tight mb-6">
                    Master Your <span className="text-[var(--color-primary)]">Focus</span>
                </h1>
                <p className="text-xl text-[var(--color-text-muted)] max-w-2xl mb-10">
                    A minimalist productivity tool compatible with your workflow.
                    Track streaks, find accountability, and stay motivated.
                </p>
                <div className="flex gap-4">
                    <Link to="/register" className="btn btn-primary text-lg px-8 py-4">
                        Start Tracking
                    </Link>
                </div>

                {/* Features */}
                <div className="grid grid-cols-1 md:grid-cols-3 gap-8 mt-24 w-full">
                    <FeatureCard
                        icon={<CheckCircle className="text-[var(--color-success)]" />}
                        title="Track Streaks"
                        desc="Build consistent habits with daily tracking and progress visualization."
                    />
                    <FeatureCard
                        icon={<Shield className="text-[var(--color-primary)]" />}
                        title="Accountability"
                        desc="Link with a partner. If you miss a session, they get notified."
                    />
                    <FeatureCard
                        icon={<Zap className="text-[var(--color-error)]" />}
                        title="Focus Mode"
                        desc="Distraction-free timer sessions to maximize your deep work."
                    />
                </div>
            </main>
        </div>
    );
};

const FeatureCard = ({ icon, title, desc }) => (
    <div className="card flex flex-col items-center text-center p-8 hover:bg-[var(--color-surface)] transition-colors">
        <div className="mb-4">
            {React.cloneElement(icon, { size: 48 })}
        </div>
        <h3 className="text-xl font-bold mb-2">{title}</h3>
        <p className="text-[var(--color-text-muted)]">{desc}</p>
    </div>
);

export default LandingPage;
